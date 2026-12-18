# SVG Protocol Coverage Inventory

This inventory tracks the project's intended **static SVG rendering** compatibility surface. It is deliberately not a claim of complete SVG 1.1 or SVG 2 conformance.

## Coverage policy

A feature is not considered complete merely because a parser accepts its syntax or a test file exists. Each requirement must eventually have:

1. A named SVG specification section / normative behavior.
2. An implementation path or an explicit unsupported result.
3. A focused parser, geometry, or rendered-output regression.
4. Boundary and failure behavior for untrusted input and resource use.
5. Executed local tests and, where visual semantics matter, comparison with an independent renderer.

Do not publish a single coverage percentage until the supported specification edition, module set, and requirement denominator are fixed. Track unsupported features explicitly rather than silently treating them as covered.

## Current module inventory

| SVG area | Source-level implementation evidence | Current assessment | Remaining work |
|---|---|---|---|
| XML document structure and namespaces | Bounded XML parsing, namespace handling, element/attribute validation, document and reference-depth limits | Implemented with extensive regression inventory | Execute full suite; audit against SVG 1.1 document-structure clauses |
| Basic shapes and paths | Rectangles, circles, ellipses, lines, polygons, polylines; path commands M/L/H/V/C/S/Q/T/A/Z | Broad static subset implemented | Audit geometry edge cases and exact path/stroke semantics |
| Coordinate systems | Affine transforms, nested SVG viewports, viewBox and preserveAspectRatio mapping; context-aware transform-origin / transform-box resolution | Broad static subset; default SVG transform origin now resolves against the active viewBox origin (L715, implemented — unverified) | Continue root-SVG transform ordering, referenced SVG/symbol viewBox origin and viewport-size parity, clip/mask resource transforms, and executed/reference validation |
| Paint and presentation | Solid colors, inherited presentation properties, gradients, Pattern paint servers, fill/stroke opacity | Broad but not complete | CSS cascade and less-common paint/style values remain audit targets; Pattern formal acceptance is pending |
| Stroke and markers | Caps, joins, dash arrays/offsets, vector-effect, marker placement, SVG 2 context-fill/context-stroke propagation, Marker viewport sizing/reference coordinates, and auto-start-reverse orientation have helper-level and rendered-geometry source regressions | Partial / acceptance pending (L144 open) | L520 covers nested-use Gradient/Pattern context-fill; L521 adds nested-use Pattern context-stroke host isolation. Still required: absolute per-host Pattern tile-phase oracles across all four patternUnits/patternContentUnits combinations, transformed multi-host instances, clipping/gaps, then execute tests and compare with an independent renderer |
| Clipping and masking | Local ClipPath and Mask resource rendering, object-bounding-box behavior, nested composition and failure recovery | Implemented subset with extensive regression inventory | Verify all coordinate/content-unit and compositing rules against normative text |
| Reusable content | Local `use` and symbol/viewBox rendering, reference-cycle/depth protection | Implemented subset | Continue auditing shadow-tree style, viewport and reference semantics |
| Filter effects | Filter graph, named results, blend/composite, color matrix, component transfer, convolution, displacement, flood, blur, image, merge, morphology, offset, tile, turbulence, drop shadow | Broad but incomplete SVG filter subset | Lighting parser/geometry foundations and an initial `feDiffuseLighting` raster path for distant, point, and spot lights are implemented with source-level tests; local execution and independent-renderer acceptance are pending, while `feSpecularLighting` now has an initial Phong-style half-vector renderer with premultiplied highlight output; local test execution and independent-renderer acceptance remain pending (L1-L3 implementation in progress; L4-L5 planned in [FILTER_LIGHTING_PLAN.md](FILTER_LIGHTING_PLAN.md)); complete primitive-attribute and region matrix; Phase C Background inputs remain under development |
| Filter background inputs | `BackgroundImage` / `BackgroundAlpha`, nested scope snapshots, Pattern integration and transactional cleanup | Phase C implementation in progress | Complete C3/C4/C5 acceptance, local execution and independent-renderer comparison |
| Raster images | Embedded/data-URI image decoding and internal-fragment SVG image references | Partial | External resource loading remains intentionally unsupported; audit supported embedded formats and sizing semantics |
| Text and fonts | Gated design in [TEXT_LAYOUT_PLAN.md](TEXT_LAYOUT_PLAN.md); render-scoped provider bridge and internal glyph-backed foreignObject line painter with ordered family fallback | Not reachable from SVG input: positive-size foreignObject is still rejected before layout; shaping/bidi/font-size unit contract remain open | L983 has an unconnected bounded SVG viewport geometry and transformed device-clip helper and clipped transactional paint entry point; transform/clip/style integration, explicit face metrics, transactional traversal and end-to-end acceptance remain planned; keep textPath, vertical writing, shaping and external fonts unsupported |
| Animation, scripting, events and DOM interaction | No dynamic browser runtime | Out of scope for the static renderer | Must remain explicitly unsupported unless a separate static-snapshot or runtime design is approved |
| External documents and network resources | Local fragment references only for supported resource types | Intentionally unsupported | Preserve fail-closed behavior; no network or filesystem resource loading |

## Immediate protocol-level corrections

- SVG filter content permits descriptive children including `title`, `desc`, and `metadata`. These nodes do not participate in the filter primitive graph and must not alter the first primitive's default input or rendered output.
- The filter traversal now skips `metadata` consistently during source-input discovery, primitive validation, and execution. `filter_metadata_content_test.go` compares rendered output with and without metadata, including metadata before, between, and after primitives, plus metadata before a first-primitive `feMerge` with an omitted `feMergeNode in` defaulting to `SourceGraphic`.

## Priority sequence

1. Finish the active Filter Background Inputs Phase C work without weakening its snapshot, scope, and allocation invariants.
2. Complete a normative primitive-by-primitive SVG 1.1 Filter Effects matrix, including explicit unsupported status for lighting primitives until implemented.
3. Audit XML/namespace, geometry/path, transforms, paint, stroke, markers, clipping, masking, `use`, and image behavior against SVG 1.1 requirements.
4. Close Pattern acceptance with executed tests and independent renderer comparisons; keep Text implementation gated by its documented entry criteria.
5. After the static SVG 1.1 target is measured, evaluate SVG 2 additions separately instead of mixing editions into one coverage number.

## Validation status

Remote GitHub source edits do not establish that Go tests passed. The recent regression additions are source-level coverage only until `go test ./...`, `go vet ./...`, and applicable race/fuzz checks execute in a working Go environment. GitHub Actions runner-allocation failures remain temporarily waived at the user's direction and are not passing test evidence.


## Lighting implementation note (2026-12-15)

The first `feDiffuseLighting` raster path is wired into the filter graph. It uses input alpha as the height field, evaluates Lambertian diffuse response for distant/point/spot sources, honors transformed light coordinates and the effective filter color space, and emits opaque light-map pixels. This remains unverified source-level implementation: run focused and full Go tests and compare canonical fixtures with an independent SVG renderer before marking diffuse lighting supported/accepted. `feSpecularLighting` has no raster implementation yet.


The initial `feSpecularLighting` raster path is now connected to filter execution. It supports distant, point, and spot sources, applies `specularConstant` / `specularExponent`, and emits premultiplied highlight pixels with alpha derived from the maximum straight-color component. This remains unverified source-level implementation; do not count it as fully supported until focused/full tests and independent renderer comparison pass.


Lighting follow-up (2026-12-15): diffuse and specular surface normals now use the full affine inverse-transpose transform, with bilinear alpha-height sampling along transformed kernel vectors. A shear regression and singular-transform rejection test were added. This remains implementation progress only; do not mark lighting as fully supported until local tests and independent renderer comparisons pass.


Lighting correction (2026-12-15): point/spot light vectors in both renderers now use the actual alpha-derived surface height (`surfaceScale`) as the sample's Z coordinate, not a fixed z=0 plane. A direct diffuse point-light regression covers the 3D vector calculation. Runtime verification remains pending.


SVG lighting update (2026-12-15): Spotlight follow-up: added exact limiting-cone boundary and focus-exponent unit tests, invalid target/focus rejection tests, and a diffuse raster regression proving that a zero-degree cone illuminates only the on-axis sample. Corrected the lighting parser comment to reflect its preflight and raster role. These are committed source-level regressions; runtime execution remains pending.


Lighting conformance correction (2026-12-15): Normative spot-light cone audit (SVG 1.1 §15.8.4): `limitingConeAngle` is an angle in degrees, and the spec's cone test is based on `-L·S < cos(angle)`; it does not impose the implementation's former 90-degree ceiling. The parser and geometry evaluator now accept angles through 180 degrees while still excluding the rear hemisphere. Added parser and geometry regressions for 120 degrees, updated the invalid upper-bound case to 181 degrees, and added a specular-lighting raster regression for cone clipping. The specification recommends smoothing/anti-aliasing at the cone boundary; current raster path still uses a hard threshold, so boundary smoothing remains an explicit conformance gap.


Lighting update (2026-12-15): Spotlight cone antialiasing: both diffuse and specular raster paths now estimate per-pixel spotlight contribution on a 4×4 subpixel grid, averaging the spot focus/cone factor instead of making a single hard center-sample decision. Added geometry coverage asserting fractional illumination for a partially covered pixel and zero contribution for a fully outside pixel; updated both raster regressions to use a narrow 2-degree cone. This is a deterministic supersampling approximation, not a claim of exact analytic coverage. Runtime execution and independent-renderer comparison remain pending.


Lighting follow-up (2026-12-15): Follow-up optimization/correctness guard: subpixel sampling is now limited to spotlights that actually specify `limitingConeAngle`. Without a limiting cone there is no cone edge to antialias, so the renderer preserves the original pixel-center focus evaluation and avoids 16 unnecessary light-factor evaluations per pixel. Added a regression comparing the no-cone helper result exactly against the center-sample angular factor. Runtime execution remains pending.


Lighting update (2026-12-15): Normative surface-normal correction: replaced the renderer's central-difference gradient with the SVG 1.1 §15.14 3×3 Sobel kernels. The implementation selects the prescribed kernel and normalization factor for interior pixels, each edge, and each corner, samples the alpha height field at the transformed kernel offsets, then applies the affine inverse-transpose conversion. Both diffuse and specular renderers share this path. Added a planar alpha-ramp regression checking all nine interior/edge/corner classes against the same analytically expected normal. This remains source-level evidence until Go tests and independent-renderer comparisons run.


Lighting edge-case update (2026-12-15): added deterministic handling for 1×N and N×1 alpha height maps. The singleton axis has no measurable height slope; the remaining axis uses centered differences for interior samples and one-sided differences at its endpoints. A 1×1 height map yields a flat normal. Added analytical regressions for all three shapes. This is an implementation-defined fallback for degenerate raster dimensions; SVG 1.1's published Sobel tables describe interior, edge, and corner cases but do not separately specify singleton-width/height images. Go test execution and independent-renderer comparison remain pending.


Lighting regression follow-up (2026-12-15): added 1×N and N×1 fixtures with non-zero image bounds origins to verify that singleton-dimension Sobel fallback uses the source rectangle's actual coordinates. This supplements the existing zero-origin singleton fixtures; it is source-level evidence only and does not change the lighting acceptance status.


Lighting regression follow-up (2026-12-15): the specular point-light path now has a focused analytical regression for alpha-derived surface height and premultiplied highlight output. This closes a test-inventory gap between diffuse and specular point-light height handling, but does not establish runtime or independent-renderer acceptance.


Lighting resource-safety follow-up (2026-12-15): both diffuse and specular lighting now preflight affine invertibility before raster writes. Added destination-atomicity regressions proving a singular transform returns an error without modifying any output byte. This improves invalid-geometry handling but remains source-level evidence; lighting conformance acceptance is still pending runtime and reference-renderer validation.


Lighting safety update (2026-12-15): diffuse and specular renderers now preflight surface scale, kernel units, and spotlight focus/cone/target geometry before raster writes. Four new output-sentinel regressions cover invalid surface scale and spotlight focus exponent in both paths, verifying failure does not partially alter the destination. Source-level coverage only; runtime and independent-renderer validation remain outstanding.


Lighting input-hardening update (2026-12-15): direct renderer calls now preflight point/spot light coordinates and lighting coefficients for finite values and normative ranges. New diffuse/specular sentinel tests cover NaN coefficients and NaN/Inf point-light positions, confirming invalid direct-call inputs are rejected before destination mutation. This is source-level coverage; runtime and reference-renderer checks remain pending.


Lighting aliasing update (2026-12-15): diffuse and specular renderers now read from an immutable snapshot of the source surface, preventing destination writes from changing later alpha-height neighborhood samples when source and destination share pixel storage. New in-place point-light regressions compare results against independent-source rendering. This remains source-level evidence pending runtime tests and resource-allocation review.


Lighting overlap regression update (2026-12-15): added diffuse and specular coverage for partially overlapping source/destination subimages backed by one parent RGBA surface. The tests exercise differing image bounds and inherited row stride, comparing the intersecting output region with an independent-source reference. Tests have not yet been executed.


Lighting snapshot bounds update (2026-12-15): added a direct regression for cloning a non-zero-origin RGBA subimage with inherited parent stride. It checks exact bounds and pixel preservation, alongside existing shared-backing overlap tests. Resource accounting remains open: the current lighting renderer API does not receive the filter pipeline's temporary-surface budget, so a bounded snapshot must be integrated through that existing accounting path rather than adding a separate hard-coded limit. Runtime tests remain pending.


Lighting temporary-surface accounting update (2026-12-15): DiffuseLighting and SpecularLighting now reserve their source snapshot from the existing filter `temporarySurfaceBudget`; the snapshot's lifetime is scoped to the primitive and released during normal or error unwinding. Standalone renderer calls retain their defensive snapshot path. Added tests requiring snapshot allocation to fail atomically when only SourceGraphic and output fit. Runtime tests remain pending.


Lighting protocol coverage update (2026-12-15): added end-to-end DiffuseLighting and SpecularLighting tests that consume a preceding named `feFlood` result via `in` and constrain output with explicit primitive `x/y/width/height`. Assertions cover expected lit pixels inside the subregion and transparent output outside. Go tests have not been run in this environment.


Lighting sampling coverage update (2026-12-15): added parser checks for single-value and anisotropic two-value fractional `kernelUnitLength`, plus surface-normal regressions using fractional/non-integer X/Y sampling distances and non-uniform affine scale. The tests assert that a planar alpha height field retains its analytic normal for fractional spacings and the expected affine-scaled normal under non-uniform transforms. Runtime execution and independent renderer comparison remain pending.


Lighting regression inventory update (2026-12-15): `filter_lighting_affine_kernel_regression_test.go` adds a planar-height analytic check for fractional anisotropic kernel spacing under rotation, non-uniform scale, shear, and reflection. This improves source-level coverage of SVG 1.1 §15.14 transformed sampling; it does not change the lighting acceptance status. Local execution and independent-renderer comparison remain required.


Lighting protocol correction (2026-12-15): the Sobel and degenerate-singleton normal paths now preserve the SVG height-field orientation `(-dH/dx, -dH/dy, 1)`; a double sign inversion that illuminated rising ramps from the wrong normal direction was corrected. Analytical edge/corner and singleton expectations were aligned, and the affine fractional-kernel regression remains part of the source-level matrix. Runtime execution and independent-renderer acceptance remain outstanding.


Lighting protocol correction (2026-12-15): diffuse and specular coefficient products are no longer clamped before multiplication by the lighting-color channels. The final per-channel output is saturated instead, matching the SVG 1.1 lighting equations for any permitted non-negative constant, including values above 1. New tinted-light tests cover both primitives. Runtime and independent-renderer verification remain pending.


Spotlight protocol test update (2026-12-15): added analytical tests for limiting cone angles of 0° and 180°, covering on-axis/off-axis behavior, forward-hemisphere restriction, and focus exponent attenuation. These tests extend source-level boundary coverage; they do not certify the pixel-level antialiasing approximation or runtime behavior.


Lighting color-space coverage update (2026-12-15): added a specular-lighting regression comparing sRGB and linearRGB for a mid-gray lighting color under a nontrivial half-vector. The test checks the expected larger encoded linearRGB highlight and premultiplied channel. This complements existing diffuse coverage; it does not yet certify end-to-end color-space conversion across the complete filter graph.


Point-light protocol coverage update (2026-12-15): added paired DiffuseLighting and SpecularLighting tests comparing point lights at different distances along the same ray. Both assert identical output, guarding SVG filter lighting against non-normative inverse-square attenuation. Tests remain unexecuted; independent renderer comparison is outstanding.


Lighting vector numeric-range coverage update (2026-12-15): 3D vector length now uses nested `math.Hypot` to avoid avoidable square overflow/underflow. Normalization rejects only the exact zero vector rather than applying a scale-dependent epsilon, with point-light tests covering very small and very large finite coordinate magnitudes. Tests have not yet been executed.


Lighting coordinate-overflow coverage update (2026-12-15): PointLight and Spotlight now normalize coordinate differences after scaling inputs, avoiding subtraction overflow for finite coordinates near the float64 limit. Direction remains valid even if the actual scalar distance is not representable. Added extreme-coordinate tests; they have not been executed.


Affine lighting coordinate coverage update (2026-12-15): DiffuseLighting and SpecularLighting now have paired PointLight/SpotLight tests under a combined affine transform (non-uniform scale, shear, translation). Transformed renders are compared pixel-for-pixel with identity renders using equivalent device-space light and target coordinates. Tests are committed but not yet executed.


Lighting transform numeric-range update (2026-12-15): affine normal transforms now normalize the linear matrix before checking its determinant, removing the scale-dependent 1e-12 cutoff and avoiding raw determinant overflow/underflow. Inverse-transpose normal construction also scales the direction before normalization for near-singular matrices. Regression cases cover 1e-200, 1e200 and a near-singular determinant. Go tests remain unexecuted.


DistantLight affine-coordinate coverage update (2026-12-15): centralized direction mapping for both diffuse and specular lighting. The 2D affine linear part transforms X/Y direction components; translation does not affect direction and Z remains unchanged before normalization. Added rotation, reflection, non-uniform scale/shear, and translation-invariance tests. Tests have not yet been executed.


Lighting numeric-range update (2026-12-15): DistantLight affine mapping now normalizes the input direction and applies a shared scale across transformed X/Y and unchanged Z before multiplication and final normalization. This preserves 3D direction ratios while avoiding overflow/underflow at extreme finite affine scales. Added 1e-300 and 1e300 regression cases. Tests remain unexecuted; lighting conformance acceptance is still pending.


DistantLight affine matrix coverage update (2026-12-15): added regression cases for extreme anisotropic scale, large/small sheared reflections, and a near-singular but representable determinant. Current assertions cover acceptance, finiteness, and unit normalization. Runtime execution and independent SVG renderer comparison remain pending; these cases do not establish full affine conformance.


Point/spot coordinate numeric-range update (2026-12-15): added a near-coincident PointLight case using adjacent float64 values around 1e308, plus SpotLight angular-factor invariance checks at uniform coordinate scales 1e-300 and 1e300. These exercise overflow-safe vector subtraction and normalized angular geometry. They do not yet prove end-to-end CTM mapping or raster conformance; runtime tests and reference-renderer comparison remain outstanding.


Affine lighting render update (2026-12-15): added render-level PointLight and SpotLight coordinate equivalence checks to both DiffuseLighting and SpecularLighting. Rotation, reflection, and shear combined with non-uniform scaling are compared with equivalent device-space light positions and targets. Current assertions focus on the center pixel of a flat opaque fixture; broader non-flat, non-zero-origin, filter-region and cross-renderer cases remain outstanding.


Non-flat/non-zero-origin lighting update (2026-12-15): added a render-equivalence matrix on a deterministic non-flat alpha height field whose image bounds have a negative X origin and positive Y origin. PointLight and SpotLight are covered in both diffuse and specular paths; multiple interior pixels compare affine-transformed lights against equivalent device-space coordinates. This does not yet cover filter primitive subregion clipping, source-boundary sampling, or external renderer agreement. Go tests remain unexecuted.


Lighting clipping update (2026-12-15): added destination-bound intersection tests for PointLight/SpotLight across diffuse and specular paths. A smaller non-zero-origin destination SubImage is compared against a full render, while sentinel pixels outside the clip are required to remain unchanged. This covers renderer destination bounds and PixOffset semantics only; SVG primitive subregion attribute processing and fractional region mapping remain unverified. Go tests have not been executed.


Filter primitive region update (2026-12-15): added tests for fractional x/y/width/height conversion to device bounds, negative fractional origins, and clipping at the right filter-region edge. The current contract is outward integer bounds followed by intersection. This does not yet establish fractional edge pixel-coverage or antialias behavior; transformed fractional regions still need render-level conformance tests.


Lighting geometry update (2026-12-15): expanded the normative Sobel edge/corner matrix to a non-zero-origin source rectangle `(-3,5)-(2,10)`. All nine positions are checked against the same planar-ramp normal. This supplements the existing zero-origin edge tests and offset-origin singleton tests; transformed edge stencils and external renderer comparisons remain open.


Lighting geometry update (2026-12-15): added a nine-position Sobel edge/corner matrix using a non-zero-origin alpha plane and a mild affine shear. The expected normal is the analytic device-space plane normal, checking that transformed stencil offsets and inverse-transpose conversion agree at image boundaries as well as in the interior. Rotation/reflection and anisotropic kernel-unit edge cases remain open; Go tests have not been executed.


Lighting coverage update (2026-12-15): added all-nine-position edge/corner tests for fractional isotropic and anisotropic kernelUnitLength values on a non-zero-origin planar alpha field. The matrix checks the analytic normal across 0.5×0.5, 0.5×1.75, and 1.25×2.5 stencil spacing. This is axis-aligned transform coverage; transformed edge-table selection under rotation/reflection remains open.


Lighting coverage update (2026-12-15): added a transformed Sobel boundary matrix over all nine source positions on a non-zero-origin alpha plane. The matrix combines quarter-turn rotation, horizontal/vertical reflection, rotated reflection, and shear with fractional isotropic and anisotropic kernelUnitLength values. The assertions compare each sampled normal with the analytic planar-height normal. This is source-level regression coverage only; local Go execution and independent renderer comparison remain outstanding.


Lighting transform coverage update (2026-12-15): expanded the transformed Sobel boundary matrix with non-cardinal 30°/45° rotations and rotated anisotropic-scale/reflection combinations. These cases complement quarter-turn transforms and shears, ensuring the test inventory includes arbitrary-angle orientation rather than only axis-swapping rotations. Tests remain source-level until executed; renderer comparison is still required.


Lighting subregion update (2026-12-15): added end-to-end DiffuseLighting and SpecularLighting fixtures with fractional primitive region x=2.25, y=1.5, width=3.5, height=4.25. The assertions verify the renderer's documented conservative integer raster bounds (floor minima, ceil maxima) and transparent pixels outside the subregion. Both lighting primitives are exercised independently; execution and independent renderer comparison remain pending.


Lighting primitiveUnits update (2026-12-15): added render-level DiffuseLighting and SpecularLighting matrices for objectBoundingBox fractional coordinates, objectBoundingBox percentage coordinates, and userSpaceOnUse viewport-relative percentages. Each case asserts the expected clipped raster rectangle and transparent output outside it. The objectBoundingBox fixtures use a non-origin target rectangle so normalized primitive coordinates must be mapped through the target geometry bounds. Tests are committed but execution and independent renderer comparison remain pending.


Lighting affine primitive-region update (2026-12-15): added end-to-end DiffuseLighting and SpecularLighting tests using primitiveUnits=objectBoundingBox under target translation, quarter-turn rotation, non-uniform scale, shear, and fractional translation. The fixtures assert the transformed conservative raster bounds and transparent pixels outside them. This extends the earlier untransformed objectBoundingBox/percentage matrix; omitted-component inheritance and independent renderer comparisons remain open. Test execution is pending.


Lighting input-subregion inheritance update (2026-12-15): added render-level DiffuseLighting and SpecularLighting fixtures with all four primitive-region attributes omitted. Both explicit named input (in="height") and implicit current input inherit a preceding feFlood's objectBoundingBox subregion through a translated target. The assertions verify the inherited device-space region and transparent output outside it. Independent renderer comparison and executable test validation remain outstanding.


Lighting partial-default inheritance update (2026-12-15): added DiffuseLighting and SpecularLighting render matrices where only selected primitive-region components are explicit (x, y, width, height, and paired x/width or y/height). Omitted components inherit the corresponding bounds from a named objectBoundingBox input after target translation. These cases specifically exercise inverse mapping of the device-space input subregion rather than the all-components-omitted fast path. Execution and independent renderer comparison remain pending.


Lighting independent-reference corpus update (2026-12-15): added standalone DiffuseLighting and SpecularLighting SVG fixtures plus a librsvg comparison harness using the repository's pngdiff tool. The fixtures cover objectBoundingBox diffuse lighting with a fractional primitive subregion, and transformed-target specular lighting with viewport-percentage userSpaceOnUse bounds. The harness records renderer/toolchain versions and retains reference/candidate PNGs plus JSON channel/alpha reports. It is comparison infrastructure only; no renderer run or conformance result is claimed yet.


Lighting reference corpus expansion (2026-12-15): added a SpotLight comparison fixture using a named `feFlood` height input and a partially explicit primitive subregion (x/width explicit; y/height inherited), with linearRGB and a translated target. The librsvg harness now includes this third fixture. It broadens reference inputs across distant, point, and spot light sources, and includes a concrete partial-inheritance case. Renderer execution and pixel results remain pending.


Lighting reference matrix expansion (2026-12-15): added dedicated `feDiffuseLighting` fixtures for PointLight and SpotLight. The corpus now exercises each of the three light-source families with both DiffuseLighting and SpecularLighting, rather than relying on one primitive's coverage to imply the other's. The diffuse additions include a named blurred SourceAlpha input, userSpaceOnUse bounds, partial primitive-region attributes, linearRGB/sRGB, and a transformed target. Reference rendering remains pending.



Lighting reference corpus update (2026-12-15): added `diffuse-affine-anisotropic-kernel.svg`, combining fractional anisotropic `kernelUnitLength`, objectBoundingBox primitive coordinates, fractional primitive bounds, PointLight, linearRGB, and translation/rotation/skew on the target. The fixture is wired into the librsvg comparison harness. This is source-level reference coverage only; no renderer comparison or Go test execution is claimed. Next add a corresponding SpecularLighting case, then execute the complete corpus and investigate pixel/alpha differences.


Lighting reference matrix update (2026-12-15): added `specular-affine-anisotropic-kernel.svg` as the SpecularLighting counterpart to the diffuse affine anisotropic fixture. The corpus now directly compares both lighting primitives under fractional anisotropic kernel sampling and composed target transforms, with PointLight and SpotLight respectively. The script includes both fixtures. This remains unexecuted reference coverage, not renderer conformance acceptance.

## Filter Effects conformance status update (2026-12-15)

The lighting fixture-authoring milestone now includes affine anisotropic DiffuseLighting and SpecularLighting cases. This completes the planned reference-input set, not the validation gate: lighting remains **Implemented — unverified** until focused/full Go checks and the librsvg comparison harness have actually run. The next implementation slice is parser-default and optional-attribute assertions, followed by a clause-linked primitive-contract matrix for all SVG 1.1 Filter Effects primitives. Do not publish a global percentage before the S0 denominator and exclusions are fixed.


### Lighting parser regression update (2026-12-15)

The parser regression suite now explicitly asserts normative default values for both lighting primitives and DistantLight/PointLight/SpotLight child attributes. It also distinguishes an omitted limitingConeAngle from explicit 0° and 180° values. This is **Implemented — unverified** source-level evidence only; focused/full Go execution and independent-renderer comparison remain pending.


Lighting parser follow-up (2026-12-15): added coverage for kernelUnitLength single-value expansion and both legal two-value separator forms (comma and whitespace). This remains source-level evidence pending actual Go execution.


## L36 — Filter primitive defaults and input contracts (2026-12-15)

The L35 lighting parser-default slice now has source-level regression coverage for primitive defaults, light-source defaults, optional spotlight cone semantics, and kernelUnitLength parsing. Runtime execution and independent-renderer comparison remain pending.

L36 starts a clause-linked SVG 1.1 Filter Effects contract audit, one primitive family at a time. The first narrow contract is feBlend: omitted mode must be equivalent to mode="normal", while its two input slots and named-result behavior remain independently tested. Added filter_blend_default_mode_test.go to compare implicit and explicit default rendering byte-for-byte.

Next:
- Continue the primitive matrix with feComposite, feOffset, feFlood, feColorMatrix, feGaussianBlur, feMorphology, feConvolveMatrix, feDisplacementMap, feTurbulence, feTile, feImage, feMerge, and the lighting primitives.
- For each row, record normative defaults, required/optional attributes, input/result behavior, units/regions, color-space rules, invalid-value handling, and allocation limits.
- Keep authored, executed, reference-compared, and accepted evidence distinct. Do not infer conformance from test-file presence.
- Keep the global SVG coverage percentage unpublished until S0 fixes a clause-level denominator and explicit exclusions.


L36 progress update (2026-12-15): added filter_offset_default_displacement_test.go. The render-level fixture verifies that omitted feOffset dx/dy produce byte-identical output to explicit dx="0" dy="0". Together with the feBlend mode regression, this starts the matrix with two independently testable default contracts. Both tests are authored but not executed; reference-renderer comparison remains pending. Next: feComposite's default operator and coefficient semantics.


### L41 — feComposite default input-region rendering (2026-12-15)

Added `filter_composite_default_input_region_render_test.go`: two named `feFlood` inputs occupy disjoint subregions, then `feComposite operator="over"` omits its own region attributes. The pixel assertions require the effective default primitive region to include both input regions while remaining transparent outside their clipped union. This is end-to-end source-level evidence and complements the existing region-helper unit tests.

Status: **Implemented — unverified**. Go execution, broader operator/input contract review, color-interpolation checks, and independent-renderer comparison remain outstanding.


feComposite operator contract follow-up (2026-12-15): `filter_composite_operator_contract_test.go` covers all six SVG 1.1 operator keywords, isolates SVG 2 `lighter` as an edition-specific extension, rejects an unknown operator, and checks that arithmetic coefficients are ignored when the operator is not `arithmetic`. Status remains **Implemented — unverified** pending Go execution and independent renderer comparison.


## L42 — feBlend color-interpolation rendering (2026-12-15)

Added `filter_blend_color_interpolation_test.go`. It checks byte-identical output for omitted versus explicit `color-interpolation-filters="linearRGB"`, confirms explicit `sRGB` differs for translucent red/blue inputs, and verifies a primitive-level `linearRGB` declaration overrides filter-level `sRGB`.

Status: **Implemented — unverified**. The source-level regression is committed; no Go execution or independent-renderer acceptance is claimed. Remaining L40 work includes end-to-end disjoint input-region pixels, broader named-result chaining, and independent renderer comparison.

L43 — feBlend default input-region rendering (2026-12-15)

Recorded `filter_blend_default_input_region_render_test.go`: render-level coverage for the omitted first input defaulting to the preceding primitive result, named second input resolution, union of disjoint input subregions, and transparent output outside that union.

Status: **Implemented — unverified**. Test execution and independent-renderer comparison remain outstanding.

## L44 — feBlend explicit primitive-subregion clipping (2026-12-15)

Added `filter_blend_explicit_subregion_render_test.go`. The fixture supplies two named full-region inputs and restricts feBlend output to an explicit 4×2 primitive subregion. It asserts the blended result inside the subregion and transparent pixels outside, covering the primitive-result hard clip.

Normative basis: Filter Effects §9.4 and §9.5 (https://www.w3.org/TR/filter-effects-1/#FilterPrimitiveSubRegion).

Status: **Implemented — unverified**. Test execution and independent-renderer comparison remain outstanding.

## L45 — feBlend disabled subregions (2026-12-15)

Added `filter_blend_nonpositive_subregion_test.go`. Four render fixtures cover zero width, zero height, negative width, and negative height. Each checks that the disabled feBlend contributes transparent output.

Normative basis: Filter Effects §9.2 and §9.4 (https://www.w3.org/TR/filter-effects-1/#CommonAttributes).

Status: **Implemented — unverified**. Runtime execution and independent renderer comparison are outstanding.

## L46 — feBlend filter/primitive region intersection (2026-12-15)

Added `filter_blend_filter_region_intersection_test.go`: the primitive subregion extends beyond a smaller filter region. The test checks that only the 4×2 intersection renders and all pixels outside it remain transparent.

Normative basis: Filter Effects §8 and §9.4 (https://www.w3.org/TR/filter-effects-1/#FilterRegion and https://www.w3.org/TR/filter-effects-1/#FilterPrimitiveSubRegion).

Status: **Implemented — unverified**. Go execution and independent renderer comparison remain pending.

## L47 — feBlend partially overlapping input regions (2026-12-15)

Added `filter_blend_partial_input_overlap_render_test.go`. The render fixture has two named opaque flood inputs with a partial overlap. It checks source-over output across the first input, the second-only tail, and transparency outside the union, covering default result-region sizing and per-pixel behavior where one input is transparent.

Normative basis: Filter Effects §9.4 and §9.5 (https://www.w3.org/TR/filter-effects-1/#FilterPrimitiveSubRegion and https://www.w3.org/TR/filter-effects-1/#feBlendElement).

Status: **Implemented — unverified**. Go execution and independent renderer comparison remain outstanding.

## L48 — feBlend translucent partial-overlap alpha (2026-12-15)

Added `filter_blend_translucent_partial_overlap_render_test.go`. The fixture blends two half-opacity named flood inputs with a partial overlap and checks premultiplied pixel values in source-only, overlap, and backdrop-only regions. The overlap expectation is approximately RGBA (128, 0, 64, 191) for normal source-over.

Normative basis: Filter Effects §9.1 and §9.5 (https://www.w3.org/TR/filter-effects-1/#FilterPrimitiveOverview and https://www.w3.org/TR/filter-effects-1/#feBlendElement).

Status: **Implemented — unverified**. Go execution and independent renderer comparison remain outstanding.

## L49 — feBlend unequal-alpha overlap (2026-12-15)

Added `filter_blend_unequal_alpha_overlap_render_test.go`. The test exercises partially overlapping named inputs with 25% source opacity and 75% backdrop opacity, checking premultiplied RGBA in source-only, overlap, and backdrop-only pixels. The normal-mode overlap expectation is approximately (64, 0, 143, 207).

Normative basis: Filter Effects §9.1 and §9.5 (https://drafts.csswg.org/filter-effects-1/#FilterPrimitiveOverview and https://drafts.csswg.org/filter-effects-1/#feBlendElement).

Status: **Implemented — unverified**. Go execution and independent renderer comparison remain outstanding.


## L50 — feBlend disjoint translucent inputs (2026-12-15)

Added `filter_blend_disjoint_translucent_inputs_render_test.go`. The test covers non-overlapping named inputs with different alpha values (25% source and 75% backdrop), asserting that each input's premultiplied color and alpha survive independently and that pixels outside their union remain transparent.

Normative basis: Filter Effects §9.4 and §9.5 (https://drafts.csswg.org/filter-effects-1/#FilterPrimitiveSubRegion and https://drafts.csswg.org/filter-effects-1/#feBlendElement).

Status: **Implemented — unverified**. Go execution and independent renderer comparison remain outstanding.


## L51 — feBlend mode formulas with unequal alpha (2026-12-15)

Added `filter_blend_unequal_alpha_pixel_test.go`. The test covers all five currently supported modes (normal, multiply, screen, darken, lighten) using distinct premultiplied colors and unequal input alpha values, checking expected output RGBA channels.

Status: **Implemented — unverified**. Go execution remains outstanding.


## L52 — feBlend no-composite mixing (2026-12-15)

Implemented the `no-composite` attribute. The new path performs the blend mixing step without Source Over compositing, retains source alpha, and does not emit backdrop-only pixels. Added `filter_blend_no_composite_test.go` for all five currently supported blend modes plus an SVG render fixture for source-alpha and region behavior.

Normative basis: Filter Effects §9.5 and Compositing and Blending §6 (https://drafts.csswg.org/filter-effects-1/#feBlendElement and https://drafts.csswg.org/compositing-1/#generalformula).

Status: **Implemented — unverified**. Go execution and independent browser comparison remain outstanding.


## L53 — feBlend no-composite render modes (2026-12-15)

Added `filter_blend_no_composite_modes_render_test.go` to exercise all five implemented blend modes with `no-composite` through SVG rendering. The fixture checks source-only and overlap pixels, retained source alpha, and transparent backdrop-only output.

Status: **Implemented — unverified**. Go execution and independent browser comparison remain outstanding.


## L54 — feBlend no-composite keyword and alpha edges (2026-12-15)

The implementation now activates `no-composite` only when its value is the normative keyword `no-composite`; empty and invalid values no longer accidentally disable Source Over. Existing render fixtures were corrected to use the specified keyword.

Added `filter_blend_no_composite_alpha_edge_test.go` for transparent source, transparent backdrop, and invalid keyword fallback behavior.

Normative basis: Filter Effects §9.5 and Compositing and Blending §6/§10 (https://www.w3.org/TR/filter-effects-1/#feBlendElement and https://www.w3.org/TR/compositing-1/#generalformula).

Status: **Implemented — unverified**. Go execution and independent browser comparison remain outstanding.


## L55 — feBlend no-composite default values (2026-12-15)

Added `filter_blend_no_composite_default_test.go` to assert that both an omitted `no-composite` attribute and an explicitly empty value retain the default Source Over compositing behavior. The fixture uses translucent red/blue inputs and checks the expected premultiplied overlap pixel.

Normative basis: Filter Effects §9.5 and Compositing and Blending §6/§10 (https://www.w3.org/TR/filter-effects-1/#feBlendElement and https://www.w3.org/TR/compositing-1/#generalformula).

Status: **Implemented — unverified**. Go execution and independent browser comparison remain outstanding.

Next feBlend audit slice:
- Verify the normative keyword is accepted exactly and that case/whitespace variants follow the specification's keyword parsing rules.
- Add a complete five-mode × alpha-edge matrix for no-composite, including fully opaque and partially transparent source/backdrop combinations.
- Add named-result chaining and primitive/filter-region interaction coverage for no-composite.
- After the feBlend contract matrix is complete, move to the next SVG 1.1 Filter Effects primitive contract rather than treating the current five blend modes as complete filter coverage.


## L56 — feBlend no-composite alpha matrix (2026-12-15)

Added `filter_blend_no_composite_alpha_matrix_test.go`. The direct surface regression crosses all five implemented blend modes with three non-zero source alpha levels and four backdrop alpha levels, including a fully transparent backdrop and fully opaque backdrop. It asserts that no-composite always retains source alpha, preserves the source exactly when backdrop alpha is zero, and maintains valid premultiplied RGB channels.

Status: **Implemented — unverified**. The test is committed but has not been executed; independent renderer comparison remains outstanding.

Next:
- Add end-to-end SVG render coverage for no-composite with named-result chaining and disjoint/overlapping input regions.
- Verify keyword parsing behavior for case and surrounding whitespace against the normative attribute grammar.
- Then close the remaining feBlend contract gaps and continue the primitive-by-primitive Filter Effects audit.


## L57 — feBlend no-composite named-result chaining (2026-12-15)

Added `filter_blend_no_composite_chain_render_test.go`. The end-to-end SVG fixture names the output of one no-composite blend and consumes it in a second blend. It checks source-only and overlapping pixels, retained source alpha through the chain, and that backdrop-only/out-of-region pixels do not expand the final result.

Status: **Implemented — unverified**. Go execution and independent browser comparison remain outstanding.

Next:
- Add explicit end-to-end cases for disjoint and partially overlapping primitive input regions, including zero-alpha source pixels.
- Confirm parsing behavior for `no-composite` keyword casing and whitespace against the normative grammar; do not assume trimming/case folding without spec support.
- Once the feBlend contract is sufficiently closed, move to feComposite and continue the Filter Effects primitive audit.


## L58 — feBlend no-composite disjoint and transparent-source regions (2026-12-15)

Added `filter_blend_no_composite_region_edge_render_test.go` with end-to-end SVG render cases for disjoint source/backdrop regions and a fully transparent source overlapping an opaque backdrop. The disjoint case asserts that the source-only pixel remains while backdrop-only pixels do not contribute; the transparent-source case asserts that backdrop color does not create output alpha.

Status: **Implemented — unverified**. The regression cases are committed but have not been executed; independent browser comparison remains outstanding.

Next:
- Review and test feBlend `no-composite` attribute parsing against the exact normative grammar, including whitespace and case handling.
- Audit the five blend modes at end-to-end SVG level for partially transparent and fully opaque inputs.
- Then begin the feComposite operator matrix (over, in, out, atop, xor, lighter, arithmetic), checking defaults, alpha edges, and named-result chaining.


## L59 — feBlend no-composite exact keyword parsing (2026-12-15)

Updated the `feBlend` dispatch to match the literal `no-composite` value exactly instead of trimming surrounding whitespace. Added `filter_blend_no_composite_keyword_test.go` covering leading/trailing whitespace, mixed/upper case, and an unknown keyword; each non-exact value must retain the normal Source Over path.

Normative basis: Filter Effects Module Level 1 §9.5 defines the attribute value as the literal `no-composite` and describes the no-alpha-compositing behavior for that attribute value (https://www.w3.org/TR/filter-effects-1/#element-attrdef-feBlend-no-composite).

Status: **Implemented — unverified**. Tests are committed but have not been executed. Independent browser comparison remains outstanding.

Next:
- Verify empty and omitted attribute behavior alongside exact keyword acceptance.
- Complete the feBlend end-to-end blend-mode/alpha matrix.
- Begin feComposite operator coverage after the feBlend contract cases are closed.


## L60 — feComposite operator formula matrix (2026-12-15)

Started the next Filter Effects primitive audit with `filter_composite_operator_matrix_test.go`. The direct surface tests cover all six Porter-Duff operators implemented by feComposite (`over`, `in`, `out`, `atop`, `xor`, `lighter`) using partially transparent premultiplied inputs, plus an arithmetic component-wise sum case with independent alpha clamping.

Normative basis: Filter Effects Module Level 1 §9.8 and Compositing and Blending Level 1 (https://www.w3.org/TR/filter-effects-1/#feCompositeElement and https://www.w3.org/TR/compositing-1/#porterduffcompositing).

Status: **Implemented — unverified**. The new tests have not been executed. The matrix is an initial operator contract slice, not full feComposite coverage.

Next:
- Add end-to-end SVG tests for feComposite default `over`, explicit operators, and invalid operator handling.
- Expand arithmetic coverage across k1–k4, negative values, and channel clamping.
- Cover alpha-zero inputs and named-result chaining.
- Resume the remaining feBlend end-to-end alpha/color-space matrix after this initial feComposite audit slice.


## L61 — feComposite arithmetic coefficient matrix (2026-12-15)

Added `filter_composite_arithmetic_matrix_test.go`. The matrix isolates each coefficient (`k1` product, `k2` source, `k3` backdrop, `k4` constant), combines all four coefficients including a negative coefficient, and checks lower/upper result clamping. Inputs use partially transparent premultiplied RGBA samples so alpha is tested by the same component-wise formula.

Normative basis: Filter Effects Module Level 1 §9.8 defines `result = k1*i1*i2 + k2*i1 + k3*i2 + k4`, with each channel result clamped to [0,1], and defines the initial value of each coefficient as 0. See https://www.w3.org/TR/filter-effects-1/#feCompositeElement.

Status: **Implemented — unverified**. The new matrix has not been run with Go tests or compared against an independent browser renderer.

Next:
- Add SVG-level tests for omitted/default `operator="over"`, explicit operators, and invalid operator rejection.
- Verify omitted arithmetic coefficients behave as zero, and reject malformed/non-finite coefficient values.
- Test Porter-Duff output extents with disjoint inputs and arithmetic behavior with transparent inputs.
- Continue feComposite named-result chaining and primitive-region coverage.


## L62 — feComposite coefficient SVG number parsing (2026-12-15)

Updated both feComposite validation and execution to parse `k1`–`k4` with the SVG decimal-number grammar rather than Go's broader `strconv.ParseFloat` grammar. Omitted/empty coefficients retain the specified initial value of zero. The new `filter_composite_coefficient_parser_test.go` covers signed decimals, exponent notation, leading/trailing decimal points, omitted values, and rejection of hexadecimal floats, NaN/Infinity, malformed exponents, unit suffixes, multiple tokens, and non-ASCII digits.

Normative basis: Filter Effects Module Level 1 §9.8 defines each coefficient as an SVG `<number>` and gives each an initial value of zero; SVG number syntax is decimal/exponent syntax, not Go-specific hexadecimal floating-point syntax. https://www.w3.org/TR/filter-effects-1/#feCompositeElement

Status: **Implemented — unverified**. Go tests have not been executed.

Next:
- Add SVG-level default/explicit operator rendering tests and verify invalid operator behavior against parser conventions.
- Test primitive subregion and output extents for non-overlapping inputs.
- Cover alpha-zero inputs and named-result chaining.


## L63 — feComposite disjoint input-region union (2026-12-15)

Added `filter_composite_input_region_test.go` to lock down the subregion input-union behavior for two-input feComposite primitives. Cases cover two disjoint named inputs, omitted `in` defaulting to the current result while `in2` references a named result, clipping the union to the filter region, and preserving an explicitly empty named-result region.

This validates the region-selection stage before pixel compositing. The renderer allocates intermediate surfaces over the destination bounds and clips each primitive result to its resolved primitive subregion; the input-region union must therefore be correct before the primitive is evaluated.

Normative basis: Filter Effects Module Level 1 §9.8 notes that the resulting image extent may grow as described by the filter primitive subregion; the general filter primitive subregion rules define how input subregions contribute to defaults. https://www.w3.org/TR/filter-effects-1/#feCompositeElement

Status: **Implemented — unverified**. Tests have not been executed; an end-to-end pixel-render test for disjoint inputs remains outstanding.

Next:
- Add end-to-end feComposite rendering tests with disjoint source/backdrop content to verify the union is retained through allocation, clipping, and final compositing.
- Add SVG-level tests for default `over`, explicit operators, and invalid operator rejection.
- Cover alpha-zero inputs and named-result chaining through the full renderer.


## L64 — feComposite Porter-Duff operators on disjoint inputs (2026-12-15)

Added `filter_composite_disjoint_porter_duff_render_test.go`, an SVG-level rendering matrix for `over`, `in`, `out`, `atop`, `xor`, and SVG 2 `lighter`. Source and backdrop are opaque floods in separate, non-overlapping named-result regions. The test checks each operator's expected surviving source-only/backdrop-only pixels and confirms pixels outside the union remain transparent.

This complements the existing arithmetic disjoint-input rendering coverage and direct operator matrix by verifying the complete SVG filter pipeline: named input lookup, default primitive subregion union, operator compositing, clipping, and final publication.

Status: **Implemented — unverified**. The Go test suite has not been executed.

Next:
- Add partially transparent disjoint-input expectations for Porter-Duff operators, including alpha preservation.
- Add overlapping edge pixels to distinguish the operators' full factor equations from their disjoint-region behavior.
- Continue SVG-level invalid-operator and malformed coefficient validation coverage.


## L65 — feComposite partially transparent disjoint-input rendering (2026-12-15)

Added `filter_composite_disjoint_alpha_render_test.go`. The SVG-level matrix uses separate named source/backdrop regions with 50% and 25% opacity and checks the source-only/backdrop-only pixels for `over`, `in`, `out`, `atop`, `xor`, and the SVG 2 `lighter` extension. It also verifies that pixels outside the union remain transparent. This extends L64 beyond opaque-only inputs and makes alpha preservation observable through the full filter pipeline.

Status: **Implemented — unverified**. The test is committed directly to `main`; local Go execution and independent renderer comparison have not been performed.

Next:
- Add overlapping partially transparent pixels to distinguish the complete Porter-Duff factor equations from disjoint-region behavior.
- Add SVG-level named-result chaining and transparent/zero-alpha edge cases for feComposite.
- Compare representative arithmetic and Porter-Duff fixtures with an independent renderer; keep each mismatch as a focused regression.
- Continue the remaining Filter Effects primitive contract matrix. Do not mark feComposite accepted until local Go tests and reference-renderer evidence are recorded.


## L66 — feComposite partially transparent overlapping-input rendering (2026-12-15)

Added `filter_composite_overlap_alpha_render_test.go`. The SVG-level matrix renders half-alpha red source and quarter-alpha blue backdrop regions with a one-pixel overlap. It asserts independently calculated premultiplied RGBA results at source-only, overlap, and backdrop-only pixels for `over`, `in`, `out`, `atop`, `xor`, and SVG 2 `lighter`, and checks that no pixels escape the input regions. This exercises the full primitive pipeline rather than only the direct surface helper.

Status: **Implemented — unverified**. The test is committed on `main`; local Go execution and independent renderer comparison remain outstanding.

Next:
- Add end-to-end feComposite named-result chaining and zero-alpha input cases, especially arithmetic intermediates.
- Add filter primitive region clipping cases where the computed union crosses the filter boundary.
- Run focused filter tests and the full Go suite in a provisioned environment; compare representative Porter-Duff and arithmetic outputs with an independent renderer.
- Continue the primitive-by-primitive Filter Effects contract audit; keep feComposite unaccepted until validation evidence is recorded.


## L67 — feComposite arithmetic zero-alpha named-result chaining (2026-12-15)

Added `filter_composite_arithmetic_zero_alpha_chain_render_test.go`. The first arithmetic primitive subtracts a half-alpha blue flood from a half-alpha red flood, producing a named intermediate with nonzero red RGB and zero alpha. A second arithmetic primitive consumes that named result and adds a constant so the preserved red component becomes observable in the final SVG render. The test checks that the final sample is visible, retains a stronger red contribution than green/blue, and remains clipped to the one-pixel input region.

This covers the complete path through arithmetic component evaluation, named-result publication/lookup, zero-alpha color-space conversion, a subsequent arithmetic primitive, and final output. It complements the earlier direct color-space and chaining regressions with a focused SVG-level case.

Status: **Implemented — unverified**. The test is committed on `main`; Go execution and independent renderer comparison remain outstanding.

Next:
- Add an end-to-end feComposite case where the default input-region union crosses the filter region and verify the final pixels are clipped exactly at the filter boundary.
- Add explicit SVG-level named-result chaining for Porter-Duff operators, including a transparent named input.
- Verify default `operator="over"` output pixels (not only parser acceptance).
- Run focused filter tests and the complete Go suite in a provisioned environment; compare representative Porter-Duff and arithmetic fixtures with an independent renderer.


## L68 — feComposite input-union clipping at the filter boundary (2026-12-15)

Added `filter_composite_filter_region_clip_render_test.go`. Two named flood inputs occupy regions that extend beyond opposite sides of an explicitly bounded userSpaceOnUse filter region. The final `feComposite operator="over"` result must retain the red and blue pixels inside the filter region while all pixels outside that boundary remain transparent.

This is an end-to-end check of the interaction between named input extents, the default two-input primitive subregion union, filter-region clipping, and final filter publication. It supplements the earlier helper-level union/clipping tests with actual SVG pixel assertions.

Status: **Implemented — unverified**. The test is committed on `main`; Go execution and independent renderer comparison remain outstanding.

Next:
- Add explicit SVG-level Porter-Duff named-result chaining, including transparent named inputs and a later primitive consuming the result.
- Verify default `feComposite` operator pixel output and omitted-input defaults in rendered SVG fixtures.
- Audit invalid operator/coefficient handling and SVG 2 `lighter` scope against normative specifications.
- Run focused filter tests and the full Go suite in a provisioned environment; compare representative cases against an independent renderer before marking this primitive accepted.


## L69 — feComposite default operator and Porter-Duff named-result chaining (2026-12-15)

Added `filter_composite_porter_duff_named_chain_render_test.go`. The SVG-level fixture creates half-alpha red and quarter-alpha blue named inputs, applies `feComposite` once with the operator omitted (the default `over`) and once with explicit `over`, then consumes the named intermediate in a second Porter-Duff `over` primitive against a zero-alpha named input. A separate `xor` case verifies that a non-default Porter-Duff result survives the same named-result publication/lookup path. The assertions check premultiplied RGBA output at the covered pixel and transparency everywhere outside the named region.

This closes an important gap between operator-acceptance tests and actual default-operator pixel semantics, while exercising named-result chaining for Porter-Duff operations rather than arithmetic only.

Status: **Implemented — unverified**. The test is committed on `main`; focused Go tests, full-suite execution, and independent renderer comparison remain outstanding.

Next:
- Add omitted `in` / `in2` default-input pixel fixtures, including the first primitive's default input and the previous primitive result.
- Audit `operator` invalid values and `k1`–`k4` parsing/ignored-value behavior against Filter Effects Level 1.
- Verify the SVG 2 `lighter` extension's exact normative status and maintain a clearly documented compatibility policy.
- Run focused filter tests and the full Go suite in a provisioned environment; compare default, Porter-Duff, and arithmetic fixtures with an independent renderer before accepting feComposite.


## L70 — feComposite omitted input defaults in SVG rendering (2026-12-15)

Added `filter_composite_default_inputs_render_test.go`. The fixture supplies a red SourceGraphic and a named blue result from the preceding `feFlood`, then invokes `feComposite operator="in"` with both `in` and `in2` omitted. The expected output is the intersection of SourceGraphic and the previous primitive result: only the blue flood's bounded region remains visible. Pixels outside that intersection must be transparent.

This adds pixel-level coverage for the default `in` = SourceGraphic and `in2` = previous primitive result behavior, complementing the explicit-input and named-result cases.

Status: **Implemented — unverified**. The test is committed on `main`; local Go execution and independent renderer comparison remain outstanding.

Next:
- Add a first-primitive case where omitted `in2` also defaults to SourceGraphic because no previous primitive result exists.
- Add omitted-input cases for other Porter-Duff operators and check default primitive subregion calculations.
- Complete the operator/coefficient normative audit, then run focused and full Go suites and independent renderer comparisons before marking feComposite accepted.


## L71 — first feComposite primitive input defaults (2026-12-15)

Added `filter_composite_first_primitive_defaults_render_test.go`. The filter begins with `feComposite operator="in"` and deliberately omits both `in` and `in2`. With no preceding filter primitive, both inputs must resolve to SourceGraphic. The fixture uses a bounded red source shape and verifies that the self-intersection preserves exactly that shape while pixels outside it remain transparent.

This isolates the first-primitive default path, complementing L70 where the second input resolves to the previous primitive result.

Status: **Implemented — unverified**. The test is committed on `main`; focused Go execution and independent renderer comparison remain outstanding.

Next:
- Add omitted-input coverage for the remaining Porter-Duff operators, including chains where the previous result is transparent or partially transparent.
- Audit primitive subregion defaults for omitted input references and named results.
- Complete the Filter Effects normative audit for operator and arithmetic coefficients; run focused/full Go tests and independent renderer comparisons before marking feComposite accepted.


## L72 — omitted feComposite inputs across Porter-Duff operators (2026-12-15)

Added `filter_composite_omitted_inputs_porter_duff_render_test.go`. The fixture supplies a full-canvas red SourceGraphic and a bounded blue result from the preceding `feFlood`, then omits both `in` and `in2` while exercising `over`, `in`, `out`, `atop`, and `xor`. It checks visible versus transparent pixels inside and outside the backdrop region, covering how the default inputs interact with each Porter-Duff operator.

Status: **Implemented — unverified**. The test is committed on `main`; focused Go execution and independent renderer comparison remain outstanding.

Next:
- Extend omitted-input pixel coverage to arithmetic and SVG 2 `lighter`, where applicable.
- Check the first-primitive default case against an independent SVG renderer.
- Finish the operator/coefficient and primitive-subregion normative audit, then run focused and full Go suites before accepting feComposite.


## L73 — omitted feComposite inputs for arithmetic and lighter (2026-12-15)

Added `filter_composite_omitted_inputs_arithmetic_lighter_render_test.go`. Both cases omit `in` and `in2`, so the source resolves to SourceGraphic and the backdrop resolves to the previous named `feFlood` result. The arithmetic case sets only `k3=1` and verifies that the previous-result contribution is visible only within its bounded region. The `lighter` case verifies additive premultiplied-channel output where the full-canvas red SourceGraphic and bounded blue backdrop overlap, while the source-only area remains red.

Status: **Implemented — unverified**. The test is committed on `main`; focused Go execution, full-suite execution, and independent renderer comparison remain outstanding.

Next:
- Audit arithmetic coefficient defaults and combinations, including negative and out-of-range values, against the Filter Effects specification.
- Verify `lighter` behavior and specification/version compatibility against independent implementations.
- Cover omitted-input behavior together with explicit primitive subregions and named-result chains.
- Run focused and full Go suites and independent pixel comparisons before marking feComposite accepted.


## L74 — feComposite arithmetic omitted coefficient defaults (2026-12-15)

Added `filter_composite_arithmetic_default_coefficients_render_test.go`. The SVG-level fixture supplies non-transparent SourceGraphic and a preceding `feFlood` result, then applies `feComposite operator="arithmetic"` without specifying any of `k1`–`k4`. Since each omitted coefficient defaults to zero, the arithmetic expression evaluates to transparent black for every component. The test checks every output pixel for zero alpha.

This complements the existing helper-level coefficient matrix with an end-to-end parser-to-renderer check for omitted coefficient defaults.

Status: **Implemented — unverified**. The test is committed on `main`; focused Go execution and independent renderer comparison remain outstanding.

Next:
- Add SVG-level arithmetic coefficient cases for individual `k1`–`k4` terms and combinations, including clipping behavior.
- Audit malformed, non-finite, negative, and out-of-range coefficient attribute handling against the specification and parser policy.
- Verify SVG 2 `lighter` semantics and version compatibility with independent renderers.
- Run focused and full Go suites and independent pixel comparisons before marking feComposite accepted.


## L75 — non-arithmetic feComposite ignores arithmetic coefficients (2026-12-15)

Added `filter_composite_non_arithmetic_coefficients_render_test.go`. The SVG fixture applies `operator="over"` to an opaque red SourceGraphic while supplying malformed and non-finite values for `k1`–`k4`. It verifies both that rendering is not rejected and that the output remains opaque red. This checks the rendering result, not merely parser acceptance, and ensures arithmetic-only parameters do not leak into other operator semantics.

Status: **Implemented — unverified**. The test is committed on `main`; focused Go execution and independent renderer comparison remain outstanding.

Next:
- Add SVG-level coefficient fixtures for each arithmetic term and representative combinations.
- Audit malformed/non-finite arithmetic coefficient parsing separately from the rule that non-arithmetic operators ignore these attributes.
- Verify `lighter` compatibility and complete the Filter Effects operator/region audit.
- Run focused and full Go suites plus independent renderer comparisons before accepting feComposite.


## L76 — feComposite omitted in2 resolves to previous primitive result (2026-12-15)

Added `filter_composite_omitted_in2_previous_result_render_test.go` and corrected the renderer's second-input default path in `filter.go`. The SVG fixture explicitly sets `in="SourceGraphic"`, omits `in2`, and uses `operator="in"` after a bounded blue `feFlood`. The expected result is the red SourceGraphic restricted to the preceding flood result's region.

The implementation previously rejected omitted `in2` during validation and routed an empty second-input name through the SourceGraphic lookup path. It now resolves an omitted second input to the current previous-primitive surface, and the default primitive-subregion calculation includes that current surface when either two-input slot is omitted. The Filter Effects Level 1 definition gives `in2` the same default behavior as `in`: SourceGraphic for the first primitive, otherwise the previous primitive result (see https://www.w3.org/TR/filter-effects-1/).

Status: **Implemented — unverified**. The code and regression test are committed on `main`; focused Go execution, full-suite execution, and independent renderer comparison remain outstanding.

Next:
- Add explicit first-primitive and non-first-primitive `in2` default cases for `feBlend` and `feDisplacementMap`, and audit their validation/runtime paths against the same common input default.
- Check named-result and primitive-subregion behavior when only one of the two input attributes is omitted.
- Add SVG-level arithmetic coefficient cases and audit invalid/non-finite coefficient handling.
- Run focused and full Go suites and independent pixel comparisons before marking feComposite accepted.


## L77 — feBlend and feDisplacementMap omitted in2 defaults (2026-12-15)

Corrected both remaining two-input primitives to follow the Filter Effects input default: omitted `in2` resolves to SourceGraphic on the first filter primitive, and to the previous primitive result thereafter. Removed validation paths that incorrectly required an explicit `in2`; runtime lookup now uses the current surface when the attribute is omitted. Also corrected first-primitive SourceGraphic discovery so an omitted second input cannot skip SourceGraphic allocation when the primary input is a different standard input.

Added:
- `filter_blend_omitted_in2_previous_result_render_test.go`: compares omitted `in2` with an explicit reference to the preceding flood result, and checks first-primitive fallback to SourceGraphic.
- `filter_displacement_map_omitted_in2_previous_result_render_test.go`: compares omitted `in2` with an explicit reference to the preceding flood result.

The default is shared by all three two-input primitives, as documented by MDN and the Filter Effects specification: https://developer.mozilla.org/en-US/docs/Web/SVG/Reference/Attribute/in2 and https://www.w3.org/TR/filter-effects-1/.

Status: **Implemented — unverified**. Changes and regression tests are committed on `main`; Go tests and independent renderer comparisons have not been run.

Next:
- Add first-primitive omitted-`in2` tests for `feComposite` and `feDisplacementMap`, including a non-SourceGraphic primary input to exercise SourceGraphic discovery.
- Audit omitted primary `in` and omitted `in2` together for each two-input primitive.
- Continue SVG-level arithmetic coefficient and filter primitive subregion coverage, then move to remaining Filter Effects primitives.
- Run focused and full Go suites plus independent renderer comparisons before marking these paths accepted.


## L78 — First-primitive and dual-omission input defaults (2026-12-15)

Added explicit first-primitive default coverage for the two remaining two-input primitives:
- `filter_composite_first_primitive_omitted_in2_render_test.go`: `feComposite` uses SourceGraphic when its first primitive omits `in2`, with an `in` value explicitly set to SourceGraphic and operator `in`.
- `filter_displacement_map_first_primitive_omitted_in2_render_test.go`: compares first-primitive omitted `in2` against explicit `in2="SourceGraphic"` using a spatially varying source image.

Added `filter_binary_primitives_omitted_both_inputs_render_test.go`, a six-case equivalence matrix for `feBlend`, `feComposite`, and `feDisplacementMap`: both `in` and `in2` omitted on the first primitive (both default to SourceGraphic), and both omitted after a named `feFlood` result (both default to the preceding result). Each implicit form is compared byte-for-byte with its explicit-input equivalent.

The expected defaults are specified by Filter Effects Level 1 and summarized in MDN's `in2` reference: https://www.w3.org/TR/filter-effects-1/ and https://developer.mozilla.org/en-US/docs/Web/SVG/Reference/Attribute/in2.

Status: **Implemented — unverified**. Tests are committed on `main`, but have not been executed. The renderer's SourceGraphic resource discovery change from L77 is exercised by the new first-primitive cases; runtime verification remains outstanding.

Next:
- Audit the shared primary-input default for first and later primitives across all supported filter primitives, not only the three two-input elements.
- Verify filter primitive subregion union/default behavior for mixed standard and named inputs.
- Continue feBlend blend-mode pixel matrices and feComposite arithmetic coefficient coverage.
- Run focused Go tests and independent renderer comparisons before accepting these cases.


## L79 — Single-input and feMergeNode default input audit (2026-12-15)

Added `filter_single_input_primitive_default_inputs_render_test.go` with implicit-versus-explicit pixel equivalence checks for:
- `feColorMatrix`
- `feComponentTransfer`
- `feGaussianBlur`
- `feMorphology`
- `feOffset`
- `feConvolveMatrix`

Each primitive is exercised as the first filter primitive (omitted `in` must resolve to `SourceGraphic`) and after a named `feFlood` result (omitted `in` must resolve to the immediately preceding primitive output).

The same file adds first-primitive and subsequent-primitive `feMergeNode` omitted-`in` comparisons against explicit `SourceGraphic` and the preceding named result respectively.

The shared default rule for `in` is specified by Filter Effects Level 1: the first primitive uses SourceGraphic, while subsequent primitives use the preceding primitive's result when `in` is omitted. See https://www.w3.org/TR/filter-effects-1/#attrdef-filter-primitive-in. The `feMergeNode` input is likewise an `in` reference within this filter input model.

Status: **Implemented — unverified**. The regression cases have been committed, but Go tests and independent browser-renderer comparisons have not been run. Existing implementation paths were audited; this stage adds equivalence coverage without changing renderer behavior.

Next:
- Audit the input semantics of less-common supported primitives, especially `feTile`, lighting primitives, `feDropShadow`, and `feImage` (which has distinct resource semantics).
- Add subregion tests where omitted inputs resolve to SourceGraphic versus a preceding named result, ensuring default input resolution and input-region unions remain aligned.
- Continue protocol coverage for unsupported or partially supported Filter Effects attributes and error handling.


## L80 — Special filter primitive input semantics audit (2026-12-15)

Audited the current input-discovery and execution paths for `feTile`, `feDiffuseLighting`, `feSpecularLighting`, `feDropShadow`, and `feImage`.

Findings:
- `feTile` is a primary-input primitive. Its omitted `in` resolves through the shared current-input path; its reference tile region is separately selected by `filterTileInputRegion`. Its output target is the tile primitive subregion, so the general input-region helper intentionally does not substitute the tile's reference-region calculation.
- `feDiffuseLighting` and `feSpecularLighting` consume the primary input as a bump map. They use the shared primary-input default and then perform lighting on a snapshot of that input.
- `feDropShadow` consumes the primary input and follows the shared primary-input default before its alpha/blur/offset/color composition pipeline.
- `feImage` is distinct: it obtains content from its `href`/internal fragment or supported data URI and is not an `in`-consuming primitive. It therefore must not be treated as a missing-`in` SourceGraphic consumer.

The normative Filter Effects specification lists `in` on the lighting and tile primitives and defines their input image roles; `feImage` instead has resource-reference semantics. See https://www.w3.org/TR/filter-effects-1/ and https://www.w3.org/TR/filter-effects/#elementdef-feimage.

Status: **Audit recorded — additional regression tests pending**. No renderer code was changed in this stage. Attempts to create the new GitHub regression-test file did not return a successful commit response, so no test creation is claimed.

Next:
- Add pixel-equivalence tests for omitted versus explicit `in` on `feTile`, both lighting primitives, and `feDropShadow`, at first and later primitive positions.
- Add a focused `feImage` test proving its resource comes from `href` and is independent of a stray `in` attribute, or reject unsupported combinations consistently.
- Add mixed-input subregion cases where SourceGraphic's filter region and a named result's primitive subregion differ, especially for tile and lighting inputs.

## L81 — Special filter primitive input defaults (2026-12-15)

Added `filter_special_primitive_default_inputs_render_test.go` with implicit-versus-explicit pixel equivalence checks for:
- `feTile`, `feDiffuseLighting`, `feSpecularLighting`, and `feDropShadow`, each tested as the first primitive (omitted `in` resolves to SourceGraphic) and after a named `feFlood` result (omitted `in` resolves to the preceding primitive result).
- `feImage` resource selection, proving that its `href`-selected content is independent of a stray `in` attribute.

This completes the source-level regression inventory identified by L80 for the special primary-input primitives. It does not change renderer behavior.

Normative basis: Filter Effects Level 1 defines the shared `in` default for filter primitives; `feImage` obtains its input from its resource reference rather than the primary-input slot. See https://www.w3.org/TR/filter-effects-1/ and https://www.w3.org/TR/filter-effects-1/#elementdef-feimage.

Status: **Implemented — unverified**. Tests are committed on `main`; local Go execution and independent-renderer comparison remain outstanding.

Next:
- Add mixed-input subregion tests where SourceGraphic's filter region and a named result's primitive subregion differ, especially for `feTile` and both lighting primitives.
- Verify `feTile` reference-region selection independently from its output primitive subregion, including disjoint and partially overlapping regions.
- Continue the primitive-by-primitive Filter Effects contract matrix with `feTurbulence`, `feImage`, and `feDropShadow` attributes/defaults, color spaces, and resource bounds.
- Run focused and full Go tests plus independent renderer comparisons when a provisioned environment is available; keep CI workflow files unchanged.

## L82 — Special filter input and subregion interaction (2026-12-15)

Added `filter_special_input_subregion_defaults_render_test.go`:
- `feTile`: after a named `feFlood` with a small, offset primitive subregion, omitted `in` is compared pixel-for-pixel with explicit `in="small"`. The tile output region is independently offset and larger, so the fixture exercises the distinction between the selected input's reference region and the tile primitive's output subregion.
- `feDiffuseLighting` and `feSpecularLighting`: each compares omitted `in` with an explicit named input whose flood subregion is smaller and offset from the lighting primitive output region.

These are targeted interaction regressions, not a complete proof of every fractional or transformed region edge. No renderer implementation was changed.

Status: **Implemented — unverified**. Tests are committed to `main`; this environment did not execute Go tests or an independent browser renderer.

Next:
- Add `feTile` reference-region cases for disjoint, partial-overlap, and fractional source regions, including SourceGraphic versus named results.
- Add lighting cases where the named input region is disjoint from, partially overlaps, and extends beyond the lighting primitive subregion; cover transformed fractional bounds.
- Audit the SVG Filter Effects rules for primitive subregion defaults, input region unions, and clipping as a single matrix across all implemented primitives.
- Continue remaining `feTurbulence`, `feImage`, and `feDropShadow` attribute/default/resource-bound coverage; preserve bounded allocations and avoid claiming conformance from authored tests alone.

## L83 — feTile disjoint and partially clipped named inputs (2026-12-15)

Added `filter_tile_disjoint_partial_named_input_render_test.go`:
- A named `feFlood` subregion wholly outside the filter region is fed to `feTile`; the complete rendered result must remain transparent.
- A named `feFlood` subregion beginning outside the filter region and extending into it is fed to `feTile`; the test asserts that the clipped overlap is tiled and that rows outside the clipped input region remain transparent.

This complements the existing empty named-input, transparent-gap, source-clipping, tile-phase, and partial-output-region tests. It specifically covers off-filter and partially clipped named-result bounds at the SVG pipeline level.

Status: **Implemented — unverified**. The test file is committed to `main`; Go tests and browser-reference comparisons have not been executed in this environment.

Next:
- Add explicit fractional named-input bounds for `feTile`, checking conservative raster bounds and repeat phase.
- Cross-check the same cases with a browser implementation and confirm whether clipping occurs at the primitive result boundary or tile sampling boundary.
- Continue lighting input-region overlap cases and the clause-linked Filter Effects matrix.

## L84 — feTile fractional named-input bounds (2026-12-15)

Added `filter_tile_fractional_named_input_render_test.go`:
- Builds a named `feMerge` pattern from two narrow `feFlood` results with fractional origins and fractional dimensions.
- The merged source has a three-pixel rasterized horizontal period: opaque red, transparent gap, opaque blue.
- `feTile` repeats that pattern across the filter output; pixel assertions verify the repeat phase and the fractional subregion's rasterized extent.

The fixture specifically exercises fractional primitive bounds feeding a named result and then the tile sampling region. It does not yet validate transformed fractional bounds or an independent browser's rasterization choices.

Status: **Implemented — unverified**. Go tests and browser-reference comparison have not been executed.

Next:
- Add negative fractional origins and fractional vertical extents, including clipping at the filter boundary.
- Compare equivalent fixtures against an independent browser renderer before changing any rounding behavior.
- Continue lighting input/output region overlap tests.

## L85 — lighting input disjoint from primitive output (2026-12-15)

Added `filter_lighting_disjoint_input_region_render_test.go`:
- Exercises both `feDiffuseLighting` and `feSpecularLighting`.
- The named `feFlood` height-map result is confined to a left-hand subregion, while the lighting primitive output region is a separate, non-overlapping right-hand subregion.
- Verifies that the lighting result is clipped to its own primitive output region and that samples outside the named input bounds behave as transparent height-field samples (flat surface), producing the expected opaque light under a top-facing distant light.

Status: **Implemented — unverified**. The Go tests have not been executed and the fixture has not been compared against an independent browser renderer. This test records current expected behavior, not an independently confirmed conformance result.

Next:
- Add partial-overlap and input-larger-than-output lighting cases for both lighting primitives.
- Exercise negative/fractional and transformed input bounds.
- Compare lighting height-field edge samples with browser reference output.

## L86 — lighting input larger than primitive output (2026-12-15)

Added `filter_lighting_larger_input_region_render_test.go`:
- Exercises `feDiffuseLighting` and `feSpecularLighting` with a named height-map result covering the full filter region.
- The lighting primitive explicitly declares a much smaller output subregion.
- Verifies that the constant opaque height field produces the expected light color inside the primitive output and that pixels outside it remain transparent; a larger input must not expand the primitive's output bounds.

Status: **Implemented — unverified**. Go tests and browser-reference comparisons have not been executed.

Next:
- Cover partial input/output overlap, negative/fractional input bounds, and transformed boundaries.
- Compare boundary height samples and output clipping against an independent browser renderer.

## L87 — lighting input and output partially overlap (2026-12-15)

Added `filter_lighting_partial_overlap_region_render_test.go`:
- Exercises both `feDiffuseLighting` and `feSpecularLighting`.
- The named height-map occupies an upper-left rectangle; the primitive output occupies a larger, offset rectangle, so only part of the input and output regions intersect.
- Verifies output alpha is opaque throughout the primitive output subregion and transparent outside it. This specifically checks that a partial input overlap does not shrink the lighting primitive's declared output region.

Status: **Implemented — unverified**. The Go tests have not been executed, and expected alpha behavior still needs comparison with a browser reference renderer.

Next:
- Add directional partial-overlap fixtures (input extending beyond each output edge).
- Cover negative/fractional and transformed input bounds.
- Compare boundary height-field samples independently.

## L88 — directional lighting input/output overlap (2026-12-15)

Added `filter_lighting_directional_overlap_region_render_test.go`:
- Exercises diffuse and specular lighting.
- Covers the named input extending beyond the output's left/top edges and a second case extending beyond its right/bottom edges.
- Verifies the lighting result remains opaque across the complete declared output rectangle and transparent outside it.

Status: **Implemented — unverified**. Go tests and independent browser-reference comparisons remain pending.

Next:
- Add negative and fractional input origins, then transformed input bounds.
- Compare height-field sampling near clipped input edges against browser output.

## L89 — negative fractional lighting input origins (2026-12-15)

Added `filter_lighting_negative_fractional_input_origin_render_test.go`:
- Exercises both diffuse and specular lighting.
- Covers negative fractional x, negative fractional y, and both origins negative.
- Uses fractional input extents and a separately declared positive primitive output subregion.
- Checks that generated output remains confined to the primitive region despite negative/fractional named-input bounds.

Status: **Implemented — unverified**. Go execution and independent browser comparison remain outstanding. The fixture's alpha expectations must be validated against a reference renderer, especially where the named input is clipped by the filter region.

Next:
- Add fractional input/output boundary overlap cases and transformed named-input bounds.
- Compare edge height-field sampling and clipping behavior against browser output.

## L90 — fractional lighting input/output overlap edges (2026-12-15)

Added `filter_lighting_fractional_input_output_overlap_render_test.go`:
- Exercises `feDiffuseLighting` and `feSpecularLighting`.
- Uses fractional named height-map origins and extents.
- Covers input extending beyond the output's left/top edges, right/bottom edges, and all four sides.
- Checks that the explicit integer primitive output subregion remains the output clip.

Status: **Implemented — unverified**. Focused Go execution and independent browser comparison remain outstanding; this fixture validates output bounds, not exact fractional edge height samples.

Next:
- Test transformed input-producing content and compare rasterized source bounds.
- Add edge-sample value assertions after establishing browser-reference pixels.

## L91 — rotated named-input bounds inherited by lighting (2026-12-15)

Added `filter_lighting_rotated_named_input_region_render_test.go`:
- Exercises both diffuse and specular lighting.
- Produces a named height-map with a fractional objectBoundingBox subregion.
- Rotates and translates the filtered target, then omits the lighting primitive's own x/y/width/height so its output region is inherited from the named input.
- Checks the resulting device-space output rectangle and transparency outside it.

Status: **Implemented — unverified**. Focused Go execution and independent browser comparison remain pending.

Next:
- Add fractional target transforms and non-axis-aligned input bounds.
- Compare transformed clipping and height-field edge samples with a browser reference.

## L92 — inherited lighting input bounds under fractional and scaled transforms (2026-12-15)

Added `filter_lighting_fractional_transform_inherited_input_region_render_test.go`:
- Exercises diffuse and specular lighting with a named objectBoundingBox height-map.
- Omits the lighting primitive's explicit region so its output inherits the named input bounds.
- Covers fractional translation and non-uniform scaling of the filtered target.
- Checks the expected device-space output rectangle and transparent pixels outside it.

Status: **Implemented — unverified**. Focused Go execution and independent browser comparison remain pending.

Next:
- Add sheared inherited input bounds and compare conservative device-space clipping.
- Verify height-field sampling at fractional transformed edges.



## L93 — sheared inherited Lighting input bounds (2026-12-15)

Added `filter_lighting_sheared_inherited_input_region_render_test.go`:
- Covers both diffuse and specular Lighting.
- Uses a named `feFlood` result with an `objectBoundingBox` subregion and omits the Lighting primitive's own region, exercising inherited input bounds.
- Applies a shear to the filtered target and checks the expected device-space bounding rectangle, transparency outside it, and the Lighting output alpha invariants.

Status: **Implemented — unverified**. The focused Go test and independent browser comparison have not been run. In particular, the conservative raster bounds and edge samples still require validation.

Next:
- Add non-uniform alpha content across a sheared fractional boundary and assert edge-height samples.
- Compare with a named/versioned independent renderer before changing rounding or clipping behavior.


## L94 — non-uniform Lighting height field under shear and fractional subregions (2026-12-15)

Added `filter_lighting_nonuniform_sheared_fractional_height_render_test.go`:
- Uses deterministic turbulence plus discrete alpha transfer to produce a multi-level named height map.
- Exercises both diffuse and specular Lighting with fractional primitive subregion coordinates.
- Applies fractional translation and shear to the filtered target, checking target clipping, output alpha invariants, and non-uniform output.

Status: **Implemented — unverified**. No Go execution or independent renderer comparison is claimed. Exact fractional edge samples remain open until a reference fixture is captured.

Next:
- Add a deterministic narrow alpha step across a fractional sheared boundary.
- Record browser/version and compare edge pixels with a documented tolerance.


## L95 — deterministic alpha-step fractional Lighting samples (2026-12-15)

Added `filter_lighting_alpha_step_sheared_fractional_sampling_test.go`:
- Uses a hand-authored sharp alpha discontinuity instead of turbulence.
- Checks bilinear height values at fractional samples on both sides of, and across, the alpha step.
- Sample coordinates represent device positions mapped through an inverse shear; the expected values are calculated from the source alpha values and interpolation weights.

Status: **Implemented — unverified**. Go execution and full SVG/browser comparison remain pending. This is a focused sampler regression, not proof of complete sheared SVG rendering conformance.

Next:
- Add end-to-end transformed SVG coverage and compare with a named/versioned browser renderer.


## L96 — sheared SVG SourceGraphic alpha-step Lighting render (2026-12-15)

Added `filter_lighting_alpha_step_sheared_svg_render_test.go`:
- Builds a spatial alpha discontinuity from adjacent SVG rectangles with distinct opacity.
- Runs both diffuse and specular Lighting against `SourceGraphic` on a group transformed by fractional translation and shear.
- Checks conservative target clipping, Lighting alpha invariants, and multiple output colors across the step.

Status: **Implemented — unverified**. The fixture has not been executed and has no independent browser pixel comparison yet; exact fractional edge values remain intentionally unspecified.

Next:
- Run focused Go tests, then compare against a recorded browser renderer/version and documented tolerance.


## L97 — Lighting SourceGraphic and SourceAlpha height equivalence (2026-12-15)

Added `filter_lighting_source_alpha_equivalence_render_test.go`:
- Verifies diffuse Lighting output is unchanged when source RGB changes but source alpha remains identical.
- Compares Lighting with `SourceGraphic` and `SourceAlpha` inputs for the same partially transparent geometry.
- Compares complete output pixel buffers, not only a single center sample.

Status: **Implemented — unverified**. No Go test execution or independent browser comparison is claimed.

Next:
- Execute the fixture and extend the same semantic checks to specular Lighting and named intermediate inputs.


## L98 — Specular Lighting alpha-only and named intermediate input semantics (2026-12-15)

Added `filter_lighting_specular_alpha_input_equivalence_render_test.go`:
- Checks specular Lighting ignores RGB changes when alpha is unchanged.
- Checks equivalent output for `SourceGraphic`, `SourceAlpha`, and a named identity-alpha intermediate.
- Uses complete pixel-buffer equality rather than a single sample.

Status: **Implemented — unverified**. Execution and independent renderer comparison are pending.


## L99 — Point/spot Lighting alpha height inputs (2026-12-15)

Added `filter_lighting_point_spot_alpha_input_render_test.go`:
- Covers specular point and spot light sources with SourceGraphic and SourceAlpha inputs.
- Checks RGB independence and full-buffer equivalence of the two standard source inputs.

Status: **Implemented — unverified**. Output visibility, execution, and independent renderer comparison are pending.


## L100 — Point/spot Lighting visible-output and named-alpha checks (2026-12-15)

Extended `filter_lighting_point_spot_alpha_input_render_test.go`:
- Requires visible specular output for both point and spot light fixtures.
- Compares SourceAlpha with a named identity-alpha intermediate for both light-source types.

Status: **Implemented — unverified**. Execution and independent renderer comparison are pending.


## L101 — Diffuse Point/Spot Lighting alpha input matrix (2026-12-15)

Added `filter_lighting_point_spot_diffuse_alpha_input_render_test.go`:
- Covers diffuse point and spot light sources with SourceGraphic and SourceAlpha.
- Checks RGB independence, full-buffer input equivalence, and non-empty output.

Status: **Implemented — unverified**. Execution and independent renderer comparison remain pending.


## L102 — Point/spot light composed affine transforms (2026-12-15)

Added `filter_lighting_point_spot_composed_transform_render_test.go`:
- Tests nested ancestor/element transforms against an equivalent composed matrix for point and spot lights.
- Exercises the complete Specular Lighting filter pipeline using a named height-map result.

Status: **Implemented — unverified**. Execution, non-empty-output validation, and independent renderer comparison remain pending.


## L103 — transformed Spotlight axis and cone-boundary rendering (2026-12-15)

Extended `filter_lighting_point_spot_composed_transform_render_test.go` with an end-to-end matrix for both `feDiffuseLighting` and `feSpecularLighting`:
- A nested ancestor transform plus element translation is compared pixel-for-pixel with the equivalent flattened affine matrix.
- The SpotLight source and pointsAt target are placed on a transformed axis, with a narrow 12-degree limiting cone so the fixture exercises the transformed cone boundary rather than only a broad, fully illuminated region.
- The test requires non-empty output and at least one partially illuminated/attenuated pixel, preventing a byte-equality assertion from passing on two empty renders.
- This is a project-internal transform-equivalence regression. It does not replace a comparison against a named/versioned independent SVG renderer, nor does it establish exact normative cone-edge antialiasing.

Status: **Implemented — unverified**. The test has been committed to `main`; no Go execution is claimed.

Next:
- Add equivalent transformed-axis coverage for DistantLight direction vectors and reflection/rotation combinations at the full filter-pipeline level.
- Run the focused Lighting test, then `go test ./...`, `go vet ./...`, race checks, and the existing librsvg reference corpus in a provisioned environment.
- Record renderer/toolchain versions and pixel tolerances before changing any lighting equations or edge-sampling behavior.


## L104 — DistantLight direction under nested rotation/reflection (2026-12-15)

Added `filter_lighting_distant_transform_render_test.go`:
- Exercises both `feDiffuseLighting` and `feSpecularLighting` through the complete SVG filter pipeline.
- Compares nested ancestor/element transforms with their explicitly composed affine matrices for a reflected/sheared case and a rotated/sheared case.
- Requires visible output as well as full pixel-buffer equivalence, avoiding vacuous equality between empty renders.
- Covers CTM composition and transformed DistantLight rendering; it is not an independent renderer comparison and does not establish full DistantLight conformance.

Status: **Implemented — unverified**. The test is committed to `main`; local Go execution remains pending.

Next:
- Add analytical end-to-end checks for transformed DistantLight direction values (including translation invariance and preservation of the Z component) rather than relying only on nested-versus-composed equivalence.
- Run focused Lighting tests, the full Go suite, vet/race checks, and the versioned librsvg reference corpus when the environment is available.


## L105 — analytical affine DistantLight direction and translation invariance (2026-12-15)

Extended `filter_lighting_render_test.go` with a direct diffuse-renderer regression:
- Computes the expected DistantLight vector from SVG azimuth/elevation, applies a non-uniform reflected/sheared affine linear matrix analytically, preserves the Z component, and normalizes the resulting 3D vector.
- Checks the rendered flat-surface pixel against the expected diffuse intensity derived from the transformed Z component.
- Re-renders with large affine translation values and requires byte-for-byte identical output, verifying that translation does not affect a directional light.
- This is an analytical renderer-level check for DistantLight direction mapping; independent renderer comparison and end-to-end SVG integration remain separate acceptance requirements.

Status: **Implemented — unverified**. The test is committed to `main`; it has not been executed in a local Go environment.

Next:
- Add the same analytical direction/output check to SpecularLighting, including its half-vector and premultiplied alpha semantics.
- Execute the focused Lighting tests and compare the canonical lighting fixtures with a recorded independent renderer before changing any equations.


## L106 — analytical affine DistantLight specular half-vector (2026-12-15)

Extended `filter_lighting_specular_test.go`:
- Independently calculates the DistantLight direction from azimuth/elevation, maps its X/Y components through a reflected, non-uniform/sheared affine linear matrix, preserves Z, and normalizes the vector.
- Builds the expected viewer/light half-vector for a flat surface and computes the specular highlight, alpha, and premultiplied RGB values analytically.
- Checks the center pixel against those expected values and verifies that large affine translations leave the complete output unchanged.
- Complements L105's diffuse intensity check; it remains a renderer-unit regression, not an independent SVG implementation comparison.

Status: **Implemented — unverified**. The test is committed to `main`; local execution and reference-renderer validation remain pending.

Next:
- Audit DistantLight azimuth/elevation boundary/default parsing and SVG 1.1 filter input/color-space interactions as a combined matrix.
- Continue the broader primitive-by-primitive Filter Effects audit; do not close Lighting acceptance until focused/full Go checks and independent renderer evidence are recorded.


## L107 — DistantLight azimuth periodicity and elevation endpoints (2026-12-15)

Added parser and geometry regressions:
- The parser accepts negative/multi-turn azimuth values and both normative elevation endpoints (-90° and +90°).
- Direction evaluation verifies azimuth periodicity across positive and negative full turns.
- Elevation endpoint checks verify the resulting direction is exactly vertical within floating-point tolerance, with the expected positive/negative Z orientation.
- Existing invalid-elevation tests continue to cover values outside the permitted interval.

Status: **Implemented — unverified**. Tests are committed to `main`; local Go execution remains pending.

Next:
- Complete the combined Lighting input/color-space matrix for SourceGraphic, SourceAlpha, and named intermediate results across diffuse/specular and distant/point/spot sources.
- Run focused and full Go validation plus the independent renderer corpus before accepting Lighting.


## L108 — Diffuse/Specular color-space matrix across all light-source types (2026-12-15)

Added two renderer-level matrix regressions:
- DiffuseLighting: DistantLight, PointLight, and SpotLight are each rendered in sRGB and linearRGB using a mid-gray lighting color and a flat alpha height field. The tests check opaque output and the expected encoded channel ranges, proving that the color-space selection affects the lighting equation for every light-source family.
- SpecularLighting: the same three light-source families are exercised in both color spaces. The tests require visible output, the expected linearRGB-versus-sRGB intensity ordering for the selected mid-gray fixture, and valid premultiplied output channels.
- These tests complement the existing SourceGraphic/SourceAlpha/named-intermediate equivalence coverage (L52–L56); they do not claim a complete end-to-end Cartesian product of all inputs, spaces, primitives, and light sources.

Status: **Implemented — unverified**. Both tests are committed to `main`; local Go execution and independent renderer comparison remain pending.

Next:
- Add end-to-end SVG pipeline cases that cross named intermediate and SourceAlpha inputs with both color spaces for PointLight and DistantLight, while reusing existing SpotLight cases.
- Validate the complete matrix against a pinned independent renderer and record pixel/alpha tolerances.


## L109 — end-to-end Lighting input and color-space equivalence (2026-12-15)

Added full SVG `Render` pipeline regressions for both `feDiffuseLighting` and `feSpecularLighting`:
- Crosses `SourceGraphic`, `SourceAlpha`, and a named `feFlood` result (`height-map`) with both `sRGB` and `linearRGB`.
- Uses equivalent half-opacity source alpha and named flood alpha so the lighting height field should be identical regardless of whether it is sourced from SourceGraphic, SourceAlpha, or the named intermediate.
- Asserts visible output and exact center-pixel RGBA equivalence across the three input forms independently in each color space.
- These are focused end-to-end equivalence checks with DistantLight; they do not yet complete the Cartesian product with PointLight and SpotLight.

Status: **Implemented — unverified**. Tests committed to `main`; execution and independent renderer comparison remain pending.

Next:
- Extend the end-to-end input/color-space equivalence matrix to PointLight and SpotLight where semantics permit, and verify input alpha handling with non-uniform alpha height fields.
- Run focused tests, full Go suite, vet/race checks, and the pinned librsvg corpus; record exact toolchain and renderer versions.


## L110 — full Lighting input matrix across all light sources (2026-12-15)

Expanded the L109 end-to-end Render tests:
- Both DiffuseLighting and SpecularLighting now cross SourceGraphic, SourceAlpha, and named `feFlood` result inputs with sRGB and linearRGB.
- Each combination is exercised with DistantLight, PointLight, and SpotLight.
- Equivalent half-opacity alpha height fields must produce identical center-pixel RGBA for the three input forms within each light-source/color-space pair.
- Every case must produce visible output; this avoids vacuous equality from unsupported or empty paths.
- The matrix covers input identity/alpha-height semantics, not every possible spatially varying alpha topology or filter primitive chaining sequence.

Status: **Implemented — unverified**. Tests are committed to `main`; no execution or independent renderer pass is claimed.

Next:
- Add non-uniform alpha-height fixtures to verify neighborhood-derived surface normals through the complete filter graph for all light sources.
- Audit default filter input behavior, named-result scope/forward references, and primitive subregion clipping interactions with lighting.
- Run focused tests, `go test ./...`, `go vet ./...`, race checks, and pinned librsvg comparisons when a provisioned environment is available.


## L111 — non-uniform alpha-derived height through complete Lighting filter graphs (2026-12-15)

Added end-to-end SVG Render tests for both DiffuseLighting and SpecularLighting:
- A horizontal SVG gradient supplies a non-uniform alpha height field rather than a flat alpha mask.
- DistantLight, PointLight, and SpotLight are each exercised against that height field.
- The test samples separated positions along the gradient and requires visible output plus a changed pixel value, checking that neighborhood-derived surface normals affect the rendered lighting.
- This extends L110's input/color-space equivalence matrix with spatially varying height; it does not replace detailed normal-vector analytical tests or independent renderer comparison.

Status: **Implemented — unverified**. Tests are committed to `main`; no local execution is claimed.

Next:
- Audit filter primitive default input behavior and named-result lookup/scope, including missing/forward references and result reuse.
- Add primitive subregion clipping and filter-region interaction coverage for Lighting.
- Run focused/full Go validation and pinned librsvg fixtures before marking Lighting complete.


## L112 — Lighting primitive subregion clipping (2026-12-15)

Added end-to-end Render tests for DiffuseLighting and SpecularLighting:
- Uses explicit `filterUnits="userSpaceOnUse"` and `primitiveUnits="userSpaceOnUse"` to make the filter and primitive coordinate spaces unambiguous.
- Restricts the lighting primitive to a 3×3 region within an 8×8 filter surface.
- Requires a visible sample inside the primitive subregion and transparent samples outside its left, right, and bottom edges.
- This verifies primitive output clipping for the two lighting primitives; intersection with a separately restricted filter region and fractional/negative subregion geometry remain follow-up cases.

Status: **Implemented — unverified**. Tests committed to `main`; no local execution is claimed.

Next:
- Cover intersection between primitive subregion and filter region, including partial overlap and fully disjoint regions.
- Verify omitted/explicit input defaults and named-result chains specifically with non-uniform alpha sources.
- Execute focused Lighting tests and independent renderer comparisons before accepting this area.


## L113 — Lighting filter-region and primitive-subregion intersection (2026-12-15)

Added `filter_lighting_filter_region_clip_render_test.go`:
- Covers both `feDiffuseLighting` and `feSpecularLighting`.
- A smaller user-space filter region clips a larger Lighting primitive output; pixels outside the intersection must remain transparent.
- A second case places the Lighting primitive subregion fully outside the filter region and requires an empty result.
- Existing L110–L112 cases already cover cross-light-source inputs, non-uniform alpha, partial input/output overlap, disjoint input/output regions, and primitive subregion clipping; this closes the distinct outer filter-region clipping case.

Status: **Implemented — unverified**. Test committed to `main`; execution and independent renderer comparison remain pending.

Next:
- Add negative/fractional primitive subregion boundary combinations with an independently clipped filter region.
- Audit invalid/forward named-result references and result-name reuse for both Lighting primitives.
- Keep Lighting acceptance open until focused/full Go tests and pinned librsvg comparison evidence are recorded.


## L114 — fractional negative Lighting subregion under filter clipping (2026-12-15)

Added `filter_lighting_fractional_negative_subregion_filter_clip_test.go`:
- Exercises DiffuseLighting and SpecularLighting with a primitive subregion whose X origin is negative and whose bounds are fractional.
- Intersects that primitive region with a separately declared fractional user-space filter region.
- Requires visible output within the conservative raster bounds of the geometric intersection and transparent output outside.
- Complements L113 partial/disjoint filter-region tests and existing negative/fractional named-input origin coverage.

Status: **Implemented — unverified**. Test committed to `main`; exact raster-edge behavior still requires execution and reference-renderer comparison.

Next:
- Audit named-result lookup for duplicate names, missing names, and forward references; compare SVG-defined fallback behavior rather than assuming parser errors.
- Add result reuse after intervening primitives for Lighting input graphs.
- Run focused tests and the pinned independent renderer corpus when a provisioned environment is available.


## L115 — Lighting consumes the latest redefined named result (2026-12-15)

Added `filter_lighting_named_result_reuse_render_test.go`:
- Covers both DiffuseLighting and SpecularLighting.
- Defines a named height result, inserts an intervening primitive under a different result name, then redefines the original result name with a different spatial subregion.
- Lighting must consume the latest result definition: visible output is restricted to the replacement result's region, not the earlier surface or the intervening primitive.
- This specifically connects named-result redefinition semantics to both Lighting implementations; generic cross-primitive result replacement was already covered elsewhere.

Status: **Implemented — unverified**. Test committed to `main`; execution remains pending.

Next:
- Probe missing and forward-referenced input names in SVG filter graphs and record the renderer's specified fallback/empty behavior.
- Cover Lighting consuming a forward reference and an unresolved name without turning implementation-specific assumptions into conformance expectations.
- Run focused/full Go validation and pinned librsvg comparisons.


## L116 — unresolved and forward Lighting input references (2026-12-15)

Added `filter_lighting_unresolved_input_fallback_render_test.go`:
- Covers both DiffuseLighting and SpecularLighting.
- A forward reference to a result declared later is compared with the equivalent first-primitive case where `in` is omitted; the specification says forward references are treated as if no result was specified.
- A reference to a nonexistent result on a subsequent primitive is compared with the equivalent omitted-`in` case, which defaults to the previous primitive result.
- Uses pixel-buffer equality against those default-input controls rather than assuming a particular hard-coded color output.

Normative basis: Filter Effects defines forward references as disallowed and treated as if no result was specified, and likewise treats references to non-existent results as if no result was specified. SVG 1.1 defines forward references as errors. This regression follows the current Filter Effects behavior. See https://www.w3.org/TR/filter-effects/ and https://www.w3.org/TR/SVGFilter/.

Status: **Implemented — unverified**. Test committed to `main`; Go execution and independent renderer comparison remain pending.

Next:
- Audit all six built-in inputs (SourceGraphic, SourceAlpha, BackgroundImage, BackgroundAlpha, FillPaint, StrokePaint) for Lighting and document implementation support boundaries.
- Verify filter-local result scope and case sensitivity, then test nested filters do not leak result names.
- Run focused/full Go validation and compare against a pinned librsvg/browser reference corpus.


## L117 — all six built-in inputs for Lighting (2026-12-15)

Added `filter_lighting_builtin_inputs_render_test.go`:
- Covers both DiffuseLighting and SpecularLighting.
- Verifies alpha-height equivalence for SourceGraphic/SourceAlpha, BackgroundImage/BackgroundAlpha, FillPaint/SourceGraphic, and StrokePaint/SourceGraphic.
- Background comparisons use an enabled new backdrop scope; paint comparisons isolate fill-only and stroke-only target geometry.
- This tests the key Lighting contract: the input alpha channel defines the height field; input RGB does not.

Status: **Implemented — unverified**. Test committed to `main`; Go execution and independent renderer comparison remain pending.

Related implementation correction:
- Removed the preflight rejection of unresolved and forward result names.
- Runtime input lookup now uses the current default input when a named result cannot be resolved.
- First-primitive unresolved references force SourceGraphic materialization so fallback has a real source surface.
- Updated the generic `feTile` unknown-input regression to assert the normative default-input behavior rather than an implementation error.

Next:
- Audit BackgroundImage/BackgroundAlpha capture boundaries and unavailable-scope behavior specifically through Lighting.
- Verify FillPaint/StrokePaint paint-server alpha, clipping, and transformed target behavior with Lighting.
- Continue result-scope and built-in input matrix coverage.

## L118 — Lighting named-result case sensitivity and filter-local scope (2026-12-15)

Added `filter_lighting_named_result_scope_render_test.go`:
- Covers DiffuseLighting and SpecularLighting.
- A result declared as `Height` must not resolve as `height`; comparison uses the equivalent omitted-input fallback.
- A result produced by one filter invocation must not be visible by name to another filter invocation; the consumer is compared with its omitted-input fallback.
- These tests exercise the existing per-invocation result map and case-sensitive Go string lookup.

Status: **Implemented — unverified**. The regression test is committed; Go execution and nested-renderer comparison remain pending.

Next:
- Exercise nested filter invocations initiated during feImage rendering to verify no outer result map or backdrop state leaks into the nested filter.
- Verify result names with whitespace normalization and repeated declarations in longer mixed primitive chains.

## L119 — nested feImage Lighting result isolation (2026-12-15)

Added `filter_lighting_nested_feimage_scope_render_test.go`:
- Covers DiffuseLighting and SpecularLighting in an outer filter and a filter invoked while rendering an feImage fragment.
- Inner filter cannot resolve an outer filter's named result.
- Outer filter cannot resolve a result created only inside the nested feImage filter.
- Outer named results created before the nested invocation remain available after it returns; compared against an equivalent result created after the nested invocation.

Status: **Implemented — unverified**. The test is committed; Go execution and independent renderer comparison remain pending.

Next:
- Exercise nested filters with BackgroundImage/BackgroundAlpha and explicit enable-background scopes.
- Cover nested feImage fragments that themselves contain feImage and filters, including reference-depth and cleanup boundaries.
- Add paint-server alpha integration cases for FillPaint/StrokePaint.

## L120 — Lighting backdrop stability across nested feImage (2026-12-15)

Added `filter_lighting_nested_feimage_background_scope_render_test.go`:
- Covers both DiffuseLighting and SpecularLighting consuming BackgroundAlpha.
- Resolves the caller's BackgroundImage before nested feImage execution, then invokes an inner filter that reads BackgroundImage and BackgroundAlpha.
- Compares the complete rendered pixel buffers with a control where the inner filter does not read backdrop inputs.

Status: **Implemented — unverified**. The regression test is committed; Go execution and independent renderer comparison remain pending.

Next: exercise Lighting against nested backdrop scopes with differing explicit regions and unavailable/disabled ancestor frames.

## L121 — Lighting backdrop inputs under explicit enable-background regions (2026-12-15)

Added `filter_lighting_background_alpha_explicit_scope_region_render_test.go`:
- Covers both `BackgroundImage` and `BackgroundAlpha` as Lighting height-map inputs.
- Covers both `feDiffuseLighting` and `feSpecularLighting`.
- Uses an explicit `enable-background="new 2 1 4 3"` region and a half-opacity backdrop.
- Compares complete output buffers against equivalent `feFlood` height maps clipped to the same region.

Status: **Implemented — unverified**. The test is committed; Go execution and independent renderer comparison remain pending.

Next:
- Add explicit tests for an unavailable nearest `new` scope nested beneath an available ancestor, using Lighting rather than only compositing primitives.
- Cover transformed and fractional enable-background region boundaries with Lighting.
- Continue FillPaint/StrokePaint integration coverage.


## L122 — use context-stroke userSpaceOnUse Pattern phase (2026-12-15)

Added `use_context_stroke_user_space_pattern_render_test.go`:
- Exercises `context-stroke` in a `<use>`-instantiated subtree with a `userSpaceOnUse` Pattern.
- The referenced root is translated independently of the `<use>` context element.
- Samples a device pixel where the Pattern phase differs between the `<use>` context CTM and the referenced-root CTM, requiring the transparent phase. This distinguishes correct context anchoring from accidental rebasing through the referenced root transform.

Status: **Regression-authored — unverified**. The focused test, full Go suite, and independent renderer comparison have not been executed. This closes one missing matrix cell only; it does not accept L87 or L88.

Next:
- Add nested-use context-stroke Pattern inheritance and non-commuting transform coverage.
- Add unresolved/wrong-type context paint-server fallback cases and verify no-context behavior.
- Execute focused/full tests and compare pinned fixtures against an independent SVG renderer.


## L123 — recursive context-stroke through nested use (2026-12-15)

Added `nested_use_context_stroke_inheritance_render_test.go`:
- Outer `<use>` supplies a solid red stroke.
- The referenced group contains a nested `<use>` whose stroke is `context-stroke`.
- Two separated descendant shapes also use `context-stroke`; both must resolve recursively to the outer paint.

Status: **Regression-authored — unverified**. This targets SVG 2 Painting's explicit recursive contextual-reference rule; no execution or independent renderer result is claimed. See https://svgwg.org/svg2-draft/painting.html#context-paint.


## L124 — recursive context-fill through nested use (2026-12-15)

Added `nested_use_context_fill_inheritance_render_test.go`:
- Outer `<use>` supplies solid red fill.
- Intermediate nested `<use>` sets `fill="context-fill"`.
- Two descendant rectangles use `context-fill`; both sampled interiors must resolve to opaque red.

Status: **Regression-authored — unverified**. Complements L123's stroke-side recursion case; does not prove general recursive paint-server references or transform inheritance.


## L125 — nested context-fill paint-server coordinate continuity (2026-12-15)

Added `nested_use_context_fill_paint_server_coordinates_render_test.go`:
- Nested `<use>` forwards an outer `userSpaceOnUse` Gradient through `context-fill`; a transformed leaf must retain the outer `<use>` coordinate frame.
- The equivalent Pattern case samples a phase that must remain transparent; rebasing through the leaf translation would incorrectly paint red.

Status: **Regression-authored — unverified**. These cases extend L124's solid-paint recursion check to both SVG paint-server families. They do not establish the full context-fill/stroke × Gradient/Pattern × units matrix.


## L126 — nested context-stroke paint-server coordinate continuity (2026-12-15)

Added `nested_use_context_stroke_paint_server_coordinates_render_test.go`:
- Nested `<use>` forwards an outer `userSpaceOnUse` Gradient through `context-stroke`; transformed leaf geometry must retain the outer context coordinate frame.
- The corresponding Pattern case checks a transparent phase that would incorrectly become red if the leaf translation rebased the paint server.

Status: **Regression-authored — unverified**. Together with L125, this adds nested-use userSpaceOnUse Gradient/Pattern cases for both context-fill and context-stroke. ObjectBoundingBox and more complex affine combinations remain open.


## L127 — nested objectBoundingBox context paint (2026-12-15)

Added `nested_use_context_paint_object_bounding_box_render_test.go`:
- `context-fill` forwards an outer `objectBoundingBox` Pattern through an intermediate nested `<use>`; the first separated leaf sample must be red while the second remains transparent under the shared outer-instance tile content.
- The equivalent `context-stroke` case checks the same shared-frame behavior on stroke geometry.

Status: **Regression-authored — unverified**. These cases specifically extend objectBoundingBox Pattern coverage to nested forwarding for both context channels. Gradient objectBoundingBox nested forwarding, transformed bounding boxes, and execution remain open.


## L128 — nested objectBoundingBox Gradient context paint (2026-12-15)

Added `nested_use_context_paint_object_bounding_box_gradient_render_test.go`:
- `TestNestedUseContextFillObjectBoundingBoxGradientUsesOuterInstanceBounds`
- `TestNestedUseContextStrokeObjectBoundingBoxGradientUsesOuterInstanceBounds`

Both tests forward an outer red-to-blue objectBoundingBox Gradient through an intermediate `<use>` using the corresponding context paint property. Samples on separated leaf geometries assert red at the beginning and blue at the end of the shared instance bounds.

Status: **Regression-authored — unverified**. Together with L127, nested objectBoundingBox Pattern and Gradient coverage now has paired fill/stroke cases. Complex affine transforms, independent renderer comparison, fallback behavior, and execution remain open.


## L129 — transformed nested Context Paint frame (2026-12-15)

Added `nested_use_context_paint_transform_composition_render_test.go`:
- `TestNestedUseContextFillGradientComposesUseTransformAndXY`
- `TestNestedUseContextStrokeGradientComposesUseTransformAndXY`

Both combine `<use x="2">` placement with `transform="scale(2 1)"` on the outer use. An intermediate nested use forwards the context paint to two separated leaf geometries; endpoint samples check that the Gradient follows the complete transformed instance frame.

Status: **Regression-authored — unverified**. Rotation/skew and non-commuting transform order remain open, as do execution and independent renderer comparison.


## L130 — sibling `<use>` Context Paint isolation (2026-12-15)

Added `sibling_use_context_paint_isolation_render_test.go`:
- `TestSiblingUseInstancesKeepContextFillIsolated`
- `TestSiblingUseInstancesKeepContextStrokeIsolated`

Two sibling instances reference the same nested-use subtree but provide different context paints (red and blue). Pixel assertions verify each instance retains its own computed context-fill/context-stroke without cross-instance leakage.

Status: **Regression-authored — unverified**. Per-instance isolation coverage is now authored for both context paint channels; execution and independent renderer comparison remain open.


## L131 — Context Paint without a context element (2026-12-15)

Added `context_paint_without_context_element_render_test.go`:
- `TestContextPaintWithoutContextElementResolvesToNone`

The test uses context-fill and context-stroke on ordinary root descendants, without a referencing `<use>` element, and checks that both resolve to no paint (transparent pixels).

Status: **Regression-authored — unverified**. Runtime execution and independent renderer comparison remain open.



## L132 — context-paint paint-server fallback propagation (2026-12-15)

Added `context_paint_reference_fallback_render_test.go`:
- A missing Gradient IRI with a solid fallback is supplied by `<use fill>` and consumed through `context-fill`; the rendered pixel must use the fallback color.
- A wrong-type local IRI with a solid fallback is supplied by `<use stroke>` and consumed through `context-stroke`; the rendered stroke pixel must use the fallback color.

Status: **Regression-authored — unverified**. This covers fallback propagation through the context-paint channel, not general IRI resolution or cycle handling. Focused/full Go execution and independent renderer comparison remain required.



## L133 — non-commuting affine Context Paint transforms (2026-12-15)

Added `nested_use_context_paint_noncommuting_affine_render_test.go`:
- `TestNestedUseContextFillGradientPreservesRotatedOuterFrame`
- `TestNestedUseContextStrokeGradientPreservesRotatedOuterFrame`

Both forward a userSpaceOnUse Gradient through an intermediate nested `<use>`. The outer instance combines translation and rotation; endpoint pixels sample the gradient after its axis is rotated into the vertical direction. These cases extend the prior scale/translation coverage to a non-commuting affine transform.

Status: **Regression-authored — unverified**. Skew/reflection, deeper transform-order combinations, focused/full Go execution, and independent renderer comparison remain open.



## L134 — skew and reflection Context Paint transforms (2026-12-15)

Added `nested_use_context_paint_skew_reflection_render_test.go`:
- `TestNestedUseContextFillGradientPreservesSkewedOuterFrame`
- `TestNestedUseContextStrokeGradientPreservesReflectedOuterFrame`

The tests pass a userSpaceOnUse Gradient through a nested `<use>` and apply skewX(30) or horizontal reflection at the outer instance. Pixel samples at opposite ends of the transformed geometry check that the context paint retains its coordinate frame and orientation.

Status: **Regression-authored — unverified**. Nested wrapper-plus-use transform composition order and paint-server fallback/cycle resolution remain open; focused/full Go execution and independent renderer comparison are still required.



## L135 — multilevel nested-use transform order for Context Paint (2026-12-15)

Added `nested_use_context_paint_multilevel_transform_order_render_test.go`:
- `TestNestedUseContextFillPreservesMultilevelTransformOrder`
- `TestNestedUseContextStrokePreservesMultilevelTransformOrder`

The outer use applies translation and rotation, the referenced wrapper applies skew, and an inner use applies scale. The tests sample both ends of the transformed geometry to verify that the context Gradient stays in the outer context-element frame while all descendant transforms compose into geometry placement.

Status: **Regression-authored — unverified**. Paint-server invalid/cyclic-reference behavior, focused/full Go execution, and independent renderer comparison remain open.



## L136 — cyclic Gradient href fallback through Context Paint (2026-12-15)

Added `context_paint_cyclic_gradient_fallback_render_test.go`:
- `TestContextFillUsesFallbackForCyclicGradientReference`
- `TestContextStrokeUsesFallbackForCyclicGradientReference`

Both use a two-node cyclic Gradient href chain. The referencing `<use>` supplies a solid SVG2 paint fallback, and the instantiated subtree consumes it via `context-fill` or `context-stroke`. The expected pixel verifies fallback survives the context-paint handoff when Gradient resolution fails.

Status: **Regression-authored — unverified**. Focused/full Go execution and independent renderer comparison remain required.



## L137 — Pattern paint-server handoff through Use Context Paint (2026-12-15)

Added `use_context_paint_pattern_fill_stroke_render_test.go`:
- `TestUseContextFillResolvesPatternPaintServer`
- `TestUseContextStrokeResolvesPatternPaintServer`

Each test supplies a userSpaceOnUse Pattern from the outer `<use>` and consumes it in the referenced geometry using `context-fill` or `context-stroke`. Pixel assertions verify that Pattern paint-server references, not only solid colors and Gradients, survive the context-paint handoff.

Status: **Regression-authored — unverified**. Mixed coordinate modes, Pattern transforms, nested Pattern href through Context Paint, focused/full Go execution, and independent renderer comparison remain open.



## L138 — transformed and href-derived nested Pattern through Context Paint (2026-12-15)

Added `use_context_paint_pattern_transform_nested_href_render_test.go`:
- `TestUseContextFillPatternTransformUsesPatternCoordinateFrame`
- `TestUseContextStrokePatternTransformUsesPatternCoordinateFrame`
- `TestUseContextFillPatternResolvesHrefDerivedNestedPattern`

The first two tests supply a translated/scaled userSpaceOnUse Pattern through the outer `<use>`, checking painted stripes and transparent gaps for context-fill and context-stroke. The third uses an href-derived nested Pattern as content of the outer Pattern and passes that outer paint through context-fill.

Status: **Regression-authored — unverified**. Mixed coordinate modes and Pattern content that itself consumes Context Paint remain open; focused/full Go execution and independent renderer comparison are required.



## L139 — mixed Pattern coordinate modes through Context Paint (2026-12-15)

Added `use_context_paint_pattern_mixed_units_render_test.go`:
- `TestUseContextFillPatternObjectBBoxTileUserSpaceContent`: objectBoundingBox tile coordinates with userSpaceOnUse content, supplied by the outer Use as context-fill.
- `TestUseContextStrokePatternUserSpaceTileObjectBBoxContent`: userSpaceOnUse tile coordinates with objectBoundingBox content, supplied by the outer Use as context-stroke.

Both tests assert repeated stripe locations and transparent tile gaps.

Status: **Regression-authored — unverified**. Do not count this area as accepted until focused Go tests and renderer comparisons confirm the pixel expectations.



## L140 — Pattern opacity and Use-instance isolation through Context Paint (2026-12-15)

Added `use_context_paint_pattern_opacity_instances_render_test.go`:
- `TestUseContextFillPatternOpacityAppliesOncePerInstance`: checks that Pattern group opacity is applied once through context-fill and that transparent gaps remain clear.
- `TestUseContextStrokePatternInstancesKeepIndependentBounds`: sends one Pattern through two differently transformed Use instances and checks each instance receives paint without leakage into the gap.

Status: **Regression-authored — unverified**. Alpha thresholds and transformed instance bounds require focused Go test execution; no pass is claimed.



## L141 — Gradient-backed Pattern content through Use Context Paint (2026-12-15)

Added `use_context_paint_pattern_gradient_content_render_test.go`:
- `TestUseContextFillPatternContentResolvesHrefGradient`: outer Use passes a Pattern as context-fill; Pattern content references an href-derived linearGradient.
- `TestUseContextStrokePatternContentResolvesHrefGradient`: same paint-server composition through context-stroke.

Both tests assert repeated opaque stripes and transparent tile gaps, covering the interaction between Use context paint, Pattern tile rendering, and Gradient href inheritance.

Status: **Regression-authored — unverified**. Do not treat as conformance-accepted until focused Go tests run and pixel expectations are checked against an independent SVG renderer.



## L142 — Context Paint references inside Pattern content (2026-12-15)

Added `use_context_paint_pattern_content_context_paint_render_test.go`:
- `TestUseContextFillPatternContentResolvesContextStroke`: a Pattern supplied as the Use instance's context-fill has Pattern content that consumes context-stroke.
- `TestUseContextStrokePatternContentResolvesContextFill`: a Pattern supplied as context-stroke has Pattern content that consumes context-fill.

The cases sample repeated colored stripes and transparent tile gaps, targeting the previously open interaction where Pattern tile content itself uses SVG2 context paint.

Status: **Regression-authored — unverified**. Confirm SVG2 semantics and expected pixels through focused Go execution and an independent conforming renderer.



## L143 — href-derived Pattern paint in Marker Context Paint (2026-12-15)

Added `pattern_marker_context_href_render_test.go`:
- `TestHrefDerivedPatternFillFlowsIntoMarkerContextFill`: a host path's fill uses an href-derived Pattern, which is consumed by the marker through context-fill.
- `TestHrefDerivedPatternStrokeFlowsIntoMarkerContextStroke`: the host path's stroke uses an href-derived Pattern, which is consumed by the marker through context-stroke.

These extend direct Pattern-to-marker handoff coverage to Pattern template inheritance through href.

Status: **Regression-authored — unverified**. Run focused Go tests and compare marker paint-server output with an independent SVG renderer before acceptance.


### SVG protocol coverage — L144: href-derived Pattern coordinate frames in Marker Context Paint (2026-12-15)

**Plan first.** L143 added href-derived Pattern paint-server handoff tests for marker context-fill and context-stroke. The next slice audits whether the Pattern's coordinate system remains anchored to the marker host when the paint is sampled inside marker geometry.

Scope:
- Compare href-derived Pattern references with equivalent explicit Pattern definitions for both context-fill and context-stroke.
- Cover inherited Pattern geometry/content attributes with a derived patternTransform override, then verify the transform is applied exactly once.
- Cover both userSpaceOnUse and objectBoundingBox tile units with non-degenerate host geometry bounds.
- Include repeated marker instances on distinct hosts to detect accidental cross-instance coordinate/bounds reuse.
- Preserve deterministic external-IRI rejection/fallback; do not add network loading.

Acceptance: render-level paired fixtures, complete pixel-buffer comparisons, focused/full Go tests and vet, plus named independent renderer comparison. Status: **Planned**; no implementation or execution is claimed by this plan entry.


L144 implementation follow-up (2026-12-15): added `pattern_marker_context_transform_render_test.go` with paired full-pixel-buffer comparisons for context-fill and context-stroke. Each fixture compares an href-derived Pattern whose `patternTransform` is explicitly overridden against an equivalent standalone Pattern definition. This is a focused userSpaceOnUse transform/inheritance regression only; objectBoundingBox host-frame coverage, multiple distinct host bounds, runtime Go execution, and independent renderer comparison remain outstanding. Status: **Regression-authored — unverified**.


L144 follow-up (2026-12-15): expanded `pattern_marker_context_transform_render_test.go` with non-degenerate rectangular host geometry and href-derived `objectBoundingBox` Pattern cases for both context-fill and context-stroke. The tests compare complete output pixel buffers against equivalent explicit Pattern definitions. This improves coverage of the host-bounds path but does not yet test two distinct host bounds in one document or independent renderer parity. All L144 fixtures remain unexecuted/unverified.


L144 multi-instance follow-up (2026-12-15): added `pattern_marker_context_instance_bounds_render_test.go`. Two differently sized host rectangles use the same href-derived objectBoundingBox Pattern and marker definition; paired context-fill/context-stroke cases compare complete pixel buffers against the equivalent explicit Pattern definition. This detects divergence between inherited and explicit definitions across distinct host bounds, but equality alone does not establish normative correctness. Still required: assert expected marker-region pixels/transparent regions, run Go tests and vet, and compare against an independent renderer. Status: **Regression-authored — unverified**.


L144 pixel-oracle hardening (2026-12-15): strengthened `pattern_marker_context_instance_bounds_render_test.go` with direct opaque-color assertions (red for context-fill and blue for context-stroke) on both href-derived and explicit Pattern outputs before the full-buffer equivalence comparison. This prevents the paired comparison from passing solely because both outputs are blank or transparent. The color check is still not a full normative spatial oracle for tile placement/marker-local transform; focused Go execution and independent renderer comparison remain outstanding. Status: **Regression-authored — unverified**.


L144 objectBoundingBox Pattern transform override follow-up (2026-12-15): extended both multi-host marker context-fill and context-stroke fixtures so the base Pattern declares `patternTransform="translate(.1 .1)"` and the href-derived Pattern overrides it with `translate(.2 0)`. The equivalent explicit Pattern uses the derived transform. Expected opaque color checks and complete-buffer comparison remain in place. This exercises href transform override in the objectBoundingBox/multiple-host matrix; it is still **Regression-authored — unverified** and does not establish exact spatial conformance without test execution/reference rendering.


L144 transform reset coverage (2026-12-15): added multi-host objectBoundingBox Marker Context Paint regressions for href-derived Pattern `patternTransform="none"` overriding a non-identity transform inherited from the base Pattern. Both context-fill (red) and context-stroke (blue) compare against equivalent explicit definitions and require visible expected-color pixels. This covers the explicit reset case in addition to non-identity derived overrides. Tests are authored but not executed; exact spatial pixel oracle and independent renderer comparison remain outstanding.


L144 transform observability follow-up (2026-12-15): added four negative-control regressions to ensure the href-derived `patternTransform` override and explicit `patternTransform="none"` reset produce pixel output different from simply inheriting the base Pattern transform. Both context-fill and context-stroke are covered. These tests complement, but do not replace, derived-versus-explicit equivalence checks. They remain unexecuted; coordinate-specific assertions and independent renderer comparison are still required.


L144 userSpaceOnUse transformed-host follow-up (2026-12-15): added paired context-fill/context-stroke regressions using href-derived userSpaceOnUse Pattern definitions across two differently sized hosts nested under a non-identity group transform. The base Pattern has non-zero x/y, non-square tile dimensions, and a transform overridden by the derived Pattern. Each derived output is compared with an equivalent explicit definition and checks for visible expected-color pixels. Regression-authored — unverified; this remains an equivalence/non-vacuity check, not an absolute spatial oracle.


L144 userSpaceOnUse transform observability (2026-12-15): added negative-control tests for both marker context-fill and context-stroke. Under the existing transformed ancestor group and multi-host fixture, a derived `patternTransform="translate(1 0)"` must produce different pixels from inheriting the base `translate(.5 0)`. This guards against silently ignored href overrides in the userSpaceOnUse coordinate frame. It still does not prove exact transform multiplication order or absolute tile placement; tests remain unexecuted and reference-renderer comparison is pending.


L144 mixed-coordinate-unit expansion (2026-12-15): added four href-derived Pattern regressions for the two mixed modes `patternUnits=userSpaceOnUse` + `patternContentUnits=objectBoundingBox` and the inverse. Each mode is exercised through Marker context-fill and context-stroke, with transformed multi-host geometry; derived definitions are compared with equivalent explicit definitions and must contain visible expected-color pixels. These are regression/equivalence checks, not per-host coordinate oracles. Execution and independent renderer validation remain outstanding.


L144 follow-up (2026-12-15): added mixed-unit Pattern transform-override negative controls for context-fill and context-stroke, plus host declaration-order reversal checks for both channels. The order-reversal fixtures use disjoint host geometries and compare complete pixel buffers, guarding against target-specific Pattern cache/state leakage between host instances. These remain regression controls, not an exact coordinate oracle; Go test/vet and independent renderer execution remain pending.

### L144 next acceptance increment — exact spatial and matrix-order oracle (2026-12-15)

The current matrix is broad in combinations but its strongest assertions are still paired-output equality, global color presence, override observability, and host-order invariance. None alone proves the absolute tile phase at a particular marker instance.

The next test increment must:
- Define marker-only sample regions for each host and assert per-host expected painted and transparent coordinates (including a tile-gap control); avoid sampling the host geometry itself.
- Compute the reference mapping from the context element's geometry frame. For objectBoundingBox, form the bbox-to-user matrix from the tight geometric bounds (stroke excluded). For userSpaceOnUse, retain the context element's user-space frame. Marker-local child coordinates must not become the paint-server bbox.
- Use non-commuting transforms (non-uniform scale + translation, then shear/rotation) to distinguish the required matrix order. Verify the SVG 2 §14.3.1 rule that patternTransform is post-multiplied to the implicit objectBoundingBox-to-user-space transform.
- Apply the oracle to both context-fill/context-stroke and all four tile/content unit combinations; preserve the existing href-equivalence and declaration-order controls as supplementary assertions.
- Record expected RGBA samples, exact fixture coordinates, local test/vet output, and independent renderer name/version.

Status remains **Regression-authored — unverified**. L144 stays OPEN; no global SVG conformance percentage is inferred from this slice.
L144 test increment (2026-12-15): added an objectBoundingBox Pattern regression fixture with non-uniform scale and translation in both non-commuting transform-list orders. Expected painted and transparent sample intervals are asserted independently for each order. This tests absolute Pattern placement and catches order reversal; it does not yet verify marker-only regions for each Marker host. Status remains Regression-authored — unverified pending Go test/vet and independent-renderer execution.

## L144 implementation increment — Marker context paint transform-list order (2026-12-15)

Added `pattern_marker_context_transform_order_render_test.go`:
- `TestMarkerContextFillPatternTransformListOrderIsObservable` compares non-commuting `translate(1 0) scale(2 1)` and `scale(2 1) translate(1 0)` Pattern transform lists through marker `context-fill`.
- `TestMarkerContextStrokePatternTransformListOrderIsObservable` repeats the order-observability check through marker `context-stroke`.
- Both fixtures use a transformed multi-host context and require visible Pattern-colored output before asserting that the two transform orders differ.

This closes one regression gap in transform-order observability for Marker context paint, but it is not yet an absolute spatial oracle: expected per-host marker-only RGBA coordinates, tile-gap controls, and all four tile/content unit combinations still need direct assertions. The tests are **Regression-authored — unverified**; no Go execution, vet, or independent renderer comparison is claimed. L144 remains **OPEN**.


L144 skew/translation order extension (2026-12-15): added paired Marker context-fill and context-stroke regressions comparing `skewX(25) translate(1 0)` with `translate(1 0) skewX(25)`. Each case requires visible Pattern paint and different complete pixel buffers. This supplements the scale/translation order tests with a shear-based non-commuting transform. It remains an observability regression, not a per-host absolute spatial oracle; tests are authored but unexecuted and independent renderer comparison remains pending. L144 remains OPEN.


L144 tile-phase boundary increment (2026-12-15): added `TestUserSpacePatternNegativeFractionalOriginPreservesTilePhase`, covering a userSpaceOnUse Pattern with negative half-unit x/y origin and explicit painted/tile-gap pixel samples across repeated tiles. Added `TestUserSpacePatternRightViewportBoundaryClipsPartialTile`, checking the final partial tile at the viewport edge and transparent gaps. These tests target phase stability and clipping, but remain authored/unexecuted; fractional antialiasing beyond the half-unit phase, transformed clipping, Go test/vet, and independent renderer comparison remain outstanding. L144 remains OPEN.


L144 fractional-period increment (2026-12-15): added `TestUserSpacePatternFractionalTilePeriodDoesNotAccumulateRoundingDrift` for a 2.5-unit userSpaceOnUse tile period and 1.5-unit painted span. Samples are deliberately selected away from fractional tile edges to distinguish repeated phase positions without conflating edge antialiasing. This is a regression specification only; test execution, transformed fractional periods, and independent renderer comparison remain outstanding. L144 remains OPEN.


L144 fractional-period regression (2026-12-15): added `TestUserSpacePatternFractionalTilePeriodDoesNotAccumulateRoundingDrift` using a 2.5-user-unit tile period and a 1.5-unit painted span. Interior pixel-center samples check successive tile starts and transparent gaps while deliberately excluding fractional edge pixels, separating phase drift from antialiasing. This remains authored but unexecuted; fractional-edge coverage and independent renderer comparison are still pending. L144 remains OPEN.


L144 transformed fractional-period increment (2026-12-15): added `TestUserSpacePatternTransformScalesFractionalTilePeriod`, applying `patternTransform="scale(2 1)"` to a 2.5-unit tile period and 1.5-unit painted span. It asserts explicit painted and transparent interior samples across three transformed repeats, checking that the complete tile lattice scales coherently. Regression authored but unexecuted; transformed clipping under rotation/shear and independent renderer comparison remain pending. L144 remains OPEN.


L144 rotated-lattice clipping increment (2026-12-15): added `TestUserSpacePatternQuarterTurnClipsTransformedTileLattice`. A 90-degree `patternTransform` rotates the full 4×4 user-space tile lattice; explicit purple/transparent samples across two repeats check the viewport intersection of tiles whose transformed origins extend beyond the left edge. Regression authored but unexecuted; rotated fractional periods, arbitrary-angle clipping, Go test/vet, and independent renderer comparison remain pending. L144 remains OPEN.


L144 shear-lattice increment (2026-12-15): added `TestUserSpacePatternSkewTransformsTileLatticeAndGaps`. The `skewX(45)` fixture checks painted and transparent samples across eight rows using the inverse-mapped lattice coordinate `u=x-y`, distinguishing a sheared repeat lattice from content-only shear or axis-aligned repetition. This is a regression oracle authored but not executed; arbitrary-angle shear, combined shear/rotation with fractional periods, focused/full Go tests, vet, and independent renderer comparison remain pending. L144 remains OPEN.


L144 fractional shear increment (2026-12-15): added `TestUserSpacePatternSkewPreservesFractionalTilePeriod`. The fixture combines a 2.5-unit user-space tile period, 1.5-unit painted span, and `skewX(45)`. It samples rows using the inverse-mapped coordinate `u=x-y`, asserting painted residues 0, 0.5, and 1 plus the stable transparent residue 2. This combines affine lattice transformation with fractional repetition without sampling antialiased edges. Regression authored, not executed; rotated/sheared clipping, full Go tests/vet, and independent renderer comparison remain pending. L144 remains OPEN.


L144 marker per-host region increment (2026-12-15): added `assertPatternColorInRegion` and paired objectBoundingBox Pattern marker tests for context-fill and context-stroke. Each test independently requires the expected opaque color inside each of the two disjoint host marker output regions, preventing a global color-presence check from being satisfied by only one host. This is a coarse per-instance painted-region oracle, not yet an exact tile-phase/transparent-gap oracle. Regression authored, not executed; independent renderer comparison and exact sample coordinates remain pending. L144 stays OPEN.


L144 marker transparency-control increment (2026-12-15): added paired context-fill/context-stroke tests that sample transparent pixels outside both host geometry and marker glyph regions. These controls complement per-host positive color checks by detecting unexpected paint leakage/enlarged marker output. They are exterior controls, not yet interior transparent Pattern tile-gap samples. Regression authored, not executed; exact per-host tile phase and independent renderer comparison remain pending. L144 remains OPEN.


## Active SVG 2 marker/context-paint workstream — L144 (2026-12-15)

SVG 2 Painting §13.2 defines `context-fill` and `context-stroke` as references to the paint layers generated for the context element. When those layers reference a paint server, its coordinate space and bounding box are also taken from that context element; the intended effect is continuity between the host geometry and its marker. SVG 2 Painting §13.7 defines the marker-local coordinate system and viewport clipping. Normative source: https://www.w3.org/TR/SVG2/painting.html

The repository currently has source-level regressions for href-derived Pattern transforms, objectBoundingBox and userSpaceOnUse context paint, mixed coordinate-unit combinations, non-commuting transform order, and multi-host marker samples. The remaining acceptance gap is an independent absolute pixel oracle for each host's painted Pattern band and transparent tile gap. Equivalence against an explicit-definition rendering is a secondary regression check, not a substitute for the normative coordinate oracle.

L144 remains **OPEN / unverified**. Required before acceptance: complete both context channels across all four tile/content coordinate combinations; assert host-specific painted, tile-gap, and clipped-exterior pixels; run focused and full Go tests plus vet; compare representative fixtures with a named independent SVG renderer. Do not report a global SVG coverage percentage.


L144 test increment (2026-12-15): `pattern_marker_context_tile_phase_render_test.go` adds per-host absolute pixel assertions for both the painted band and transparent gap of a partial objectBoundingBox Pattern, separately for marker context-fill and context-stroke. This is regression-authored source evidence only. The expected coordinates, focused/full Go suite, vet, and independent renderer comparison remain unverified; L144 stays OPEN.


L144 test refinement (2026-12-15): the Marker fixture now uses a rectangular context-paint target with a widened marker context-stroke, ensuring sampled stroke-channel pixels are within the stroke geometry. The test file also adds userSpaceOnUse/userSpaceOnUse absolute per-host Pattern band and transparent-gap assertions for context-fill and context-stroke. These changes are not yet executed or independently renderer-validated; L144 remains OPEN.


L144 mixed-unit regression increment (2026-12-15): added two-host Marker context-fill/context-stroke coverage for both mixed patternUnits/patternContentUnits directions. Each marker region must contain both red Pattern paint and transparent tile-gap pixels. This closes a missing mixed-mode instance-presence/gap test slice but does not yet establish exact absolute tile phase; test execution and independent renderer validation remain outstanding.


L144 host declaration-order regression (2026-12-15): added eight raster-equivalence subtests spanning all four Pattern tile/content coordinate combinations and both context paint channels. Each compares two non-overlapping host paths rendered in forward and reversed DOM order to detect accidental shared contextual state. This checks order independence only; absolute mixed-unit band/gap phase and clipping controls remain outstanding. Not executed; L144 remains OPEN.


L144 marker viewport clipping tests (2026-12-15): added separate context-fill and context-stroke Pattern fixtures with marker child geometry extending beyond the marker viewBox. Tests compare default marker overflow against explicit hidden overflow, assert visible red pixels within the viewport, and check exterior alpha controls. Source only; not executed or independently validated. L144 remains OPEN.


L144 overflow-mode follow-up (2026-12-15): corrected the interior/exterior sample regions in the marker viewBox tests and added context-fill/context-stroke `overflow="visible"` probes that expect Pattern paint outside the viewport, contrasting with hidden overflow. Not executed; pixel-phase assumptions and renderer behavior remain unverified. L144 remains OPEN.


L144 transformed-host overflow regressions (2026-12-15): added context-fill/context-stroke cases with a translated, rotated, non-uniformly scaled host. They assert default/hidden raster equivalence and that visible overflow changes the raster. Corrected the context-stroke interior and exterior sample coordinates. The implementation's overflow branch was source-reviewed, but no Go test execution or independent renderer comparison has occurred; L144 remains OPEN.


L144 Pattern tile-gap clipping regressions (2026-12-15): added separate context-fill/context-stroke tests requiring both Pattern paint and transparent tile gaps within the Marker viewBox after hidden-overflow clipping. These are authored but unexecuted; no pass claim is made and L144 remains OPEN.


L144 sample-coordinate correction (2026-12-15): after tracing Marker placement through `nestedSVGViewportMatrix`, the untransformed viewport is located at the host endpoint and covers pixel rows 3–6, not 1–4. Updated context-fill/context-stroke interior scans and tile-gap scans accordingly, and moved exterior controls to valid outside rows 2 and 7. This corrects a prior false-positive risk in the gap checks. Tests remain unexecuted; L144 remains OPEN.


L144 two-host clipping increment (2026-12-15): added `pattern_marker_context_two_host_clip_render_test.go`. The new matrix covers both mixed Pattern tile/content coordinate directions and both Marker context-paint channels. Two spatially disjoint, non-uniformly scaled hosts are checked independently: each must paint inside its own Marker viewport, hidden overflow must leave that host's exact exterior strip transparent, and visible overflow must paint that same strip. This closes a per-instance clipping-isolation gap; it does not yet establish absolute alternating Pattern band/gap phase at both hosts. Regression-authored — unverified; focused/full Go execution, vet, and independent renderer comparison remain pending. L144 remains OPEN.


L144 mixed-unit absolute sampler increment (2026-12-15): added `pattern_marker_context_mixed_unit_absolute_phase_test.go`. It extends the direct sampler oracle to both mixed coordinate directions: objectBoundingBox tile placement with userSpaceOnUse content, and userSpaceOnUse tile placement with objectBoundingBox content. Each mode samples a known red-band point and transparent-gap point for two distinct host bounding boxes under different non-commuting affine transforms. This isolates the tile-placement phase after the content tile has been rasterized; it does not by itself validate mixed content rasterization or end-to-end Marker paint wiring. Regression-authored — unverified; focused/full Go execution and independent renderer comparison remain pending. L144 remains OPEN.

## Filter Effects protocol increment — arithmetic color-space chain (2026-12-16)

`filter_composite_arithmetic_color_space_matrix_chain_test.go` adds an end-to-end matrix for `feComposite operator="arithmetic"` across explicit `sRGB`, explicit `linearRGB`, and the omitted color-space default. The chain carries transparent RGB through a named result and identity `feColorMatrix` into a downstream arithmetic composite; it checks visible channel contribution, primitive-region clipping, and default equivalence to `linearRGB`. This is authored regression evidence only. The Filter Effects row remains partial until focused/full Go tests and a named independent-renderer comparison execute successfully; no global SVG coverage percentage is inferred.

## Filter Effects protocol increment — arithmetic disjoint input bounds (2026-12-16)

`filter_composite_arithmetic_disjoint_input_bounds_render_test.go` adds an end-to-end SVG regression with two named `feFlood` inputs occupying disjoint regions, combined by `feComposite operator="arithmetic"` using the source and second-input coefficients. It checks source-only red output, second-input-only blue output, and transparent pixels between the input regions. This is authored regression evidence only; the Filter Effects area remains partial pending local Go execution and independent-renderer comparison. No global SVG coverage percentage is inferred.

## Filter Effects protocol increment — arithmetic overlap and k4 region (2026-12-16)

`filter_composite_arithmetic_overlap_and_constant_render_test.go` adds two SVG render matrices: partially overlapping named inputs with explicit source/second-input contributions, and a disjoint-input case where `k4` contributes a constant over an explicitly bounded primitive subregion. Assertions distinguish input-only, overlap, constant-filled, and outside-subregion pixels. Regression-authored only; Go execution and independent renderer comparison remain outstanding. No global SVG coverage percentage is inferred.

## Filter Effects protocol increment — named-result default primitive subregion (2026-12-16)

`filter_named_result_default_primitive_region_render_test.go` adds an SVG-level regression in which a narrow named `feFlood` result feeds an `feColorMatrix` without explicit primitive-region attributes. Pixel assertions require the consumer's default subregion to inherit the named producer's bounds, with transparency outside. Authored regression only; Go execution and independent renderer comparison remain pending. No global SVG coverage percentage is inferred.

## Filter Effects protocol increment — input-region union, explicit override, and empty results (2026-12-16)

`filter_primitive_region_union_override_empty_render_test.go` adds coverage for the default subregion union of two disjoint named inputs, an explicit primitive subregion overriding that default and applying the arithmetic `k4` term across its declared bounds, and an empty named-result subregion remaining empty through a downstream `feColorMatrix`. The tests are authored but not executed; no global SVG coverage percentage is inferred.

## Filter Effects protocol increment — feBlend and feMerge input-region unions (2026-12-16)

`filter_blend_merge_named_input_region_render_test.go` adds separate SVG render regressions for `feBlend` with two disjoint named inputs and `feMerge` with two named `feMergeNode` inputs. Both assert pixels at each input region and transparency in the gap, covering union-based default primitive subregions. Tests are authored but not executed; no global SVG coverage percentage is inferred.

## Filter Effects protocol increment — default CURRENT input regions (2026-12-16)

`filter_default_current_input_region_render_test.go` adds SVG regressions for an omitted `feMergeNode in` alongside an explicit named input, and an `feBlend` with omitted primary `in` plus explicit named `in2`. The fixtures distinguish the current result from the named result using disjoint red/blue flood regions, asserting both output regions and a transparent gap. Tests are authored but not executed; no global SVG coverage percentage is inferred.

## Filter Effects protocol increment — repeated default CURRENT inputs (2026-12-16)

`filter_default_current_input_region_unit_test.go` adds direct geometry assertions for `feBlend` with both inputs omitted, `feMerge` with multiple omitted `feMergeNode in` attributes, and a mixed current-plus-named merge input union. The checks isolate default-input region resolution from raster compositing. Tests are authored but not executed; no global SVG coverage percentage is inferred.

## Filter Effects protocol increment — unresolved named-result fallback (2026-12-16)

Fixed default primitive-region calculation to match filter input lookup: unresolved/forward named-result references now contribute the current previous-primitive region instead of being omitted from the input union. Defined empty named results remain empty and do not trigger fallback. `filter_unresolved_named_input_region_test.go` covers both `feBlend` input positions, `feMergeNode`, and the defined-empty control case. Tests are authored but not executed; no global SVG coverage percentage is inferred.

## Filter Effects protocol increment — forward-reference blend region rendering (2026-12-16)

Added `filter_unresolved_named_input_region_render_test.go`, comparing a forward-referenced `feBlend` primary input with an omitted primary input. The fixture uses separated current and named-result primitive subregions and keeps the blend output alive after the later result declaration, checking that unresolved input fallback and default-region union agree at render level. Existing unresolved-input lighting and tile render tests were inspected and not duplicated. Test is authored but not executed; no global SVG coverage percentage is inferred.


## Filter Effects protocol increment — forward-reference fallback for feMergeNode and feComposite (2026-12-16)

`filter_unresolved_named_input_region_additional_render_test.go` adds SVG-level comparisons between unresolved forward references and omitted inputs for `feMergeNode` and `feComposite`. The fixtures preserve the preceding current result and a disjoint named result, then define the referenced name later; complete pixel-buffer equality is required. This guards consistency between input lookup fallback and default primitive-subregion union. Tests are authored but not executed; no global SVG coverage percentage is inferred.

## Filter Effects protocol increment — feDisplacementMap forward-reference input fallback (2026-12-16)

`filter_unresolved_named_input_region_displacement_test.go` adds a direct region-union assertion and an SVG-level forward-reference-versus-omitted-input render comparison for `feDisplacementMap`. It verifies that unresolved primary input fallback uses CURRENT while the named secondary input's subregion remains part of the default primitive region. Tests are authored but not executed; no global SVG coverage percentage is inferred.

## Filter Effects protocol increment — feTile forward-reference and empty-result semantics (2026-12-16)

`filter_tile_forward_reference_test.go` covers unresolved `feTile in` fallback to CURRENT at both the region-helper and rendered-pixel levels. It also locks in the important distinction that a defined named result with an empty region remains empty rather than falling back. Tests are authored but not executed; no global SVG coverage percentage is inferred.

## Filter Effects protocol increment — built-in input/source allocation matrix (2026-12-16)

`filter_builtin_input_source_allocation_test.go` covers the six built-in input keywords across first-primitive single-input, dual-input primary/secondary, and merge-node allocation decisions. It also verifies later explicit SourceGraphic/SourceAlpha references are not hidden by an earlier FillPaint-only primitive. Tests are authored but not executed; this is targeted decision-matrix coverage, not a claim of complete SVG protocol coverage.

## Filter Effects protocol increment — primitive input-slot dispatch matrix (2026-12-16)

`filter_primitive_input_slot_dispatch_test.go` covers all 17 primitive names found in the current validation/render dispatch and asserts primary-input participation and the number/content of consumed input slots. It also covers nil input and feMergeNode-only slot enumeration. Tests are authored but not executed. This matrix records current implementation behavior and does not imply full SVG Filter Effects conformance.

## Filter Effects protocol increment — feDropShadow default input parity (2026-12-16)

`filter_dropshadow_default_input_render_test.go` checks first-primitive omitted-`in` parity with `SourceGraphic`, and later-primitive omitted-`in` parity with an explicitly named previous `feFlood` result. Both assertions compare the complete pixel buffer. Tests are authored but not executed. The validation and render dispatch inventories were also cross-checked: both contain the same 17 supported primitive names.

## feComponentTransfer: empty tableValues identity (2026-12-16)

Implemented the Filter Effects empty-list rule for `feFuncR/G/B/A`: empty `tableValues` with `type="table"` or `type="discrete"` is an identity transfer. Parser no longer rejects the empty list; evaluators explicitly return the input channel for zero entries. Added `filter_component_transfer_empty_table_identity_test.go` for omitted and whitespace-only values and complete rendered pixel-buffer equivalence with explicit identity. Tests authored, not executed. Spec reference: [Filter Effects 1.2 component transfer functions](https://www.w3.org/TR/SVGFilter/) and [MDN tableValues](https://developer.mozilla.org/en-US/docs/Web/SVG/Reference/Attribute/tableValues).

## feComponentTransfer: duplicate channel function last-wins (2026-12-16)

Conformance fix: repeated `feFuncR/G/B/A` children are no longer rejected. The last occurrence for a channel now wins, preserving document order as required by Filter Effects. Added `filter_component_transfer_duplicate_last_wins_test.go`: parser assertion, pixel-buffer parity against a document containing only the last definition, and order-reversal behavior. Tests authored but not executed. Normative reference: [Filter Effects Module Level 1 — feComponentTransfer](https://drafts.csswg.org/filter-effects-1/#feComponentTransfer), which specifies that the last occurrence is used when more than one transfer function of the same kind is specified.

## Filter Effects descriptive child content (2026-12-16)

`feComponentTransfer` accepts descriptive elements alongside `feFuncR/G/B/A`; each transfer-function element also permits descriptive children. `feMerge` likewise permits descriptive elements around its `feMergeNode` children. Updated parsing/validation and merge execution to ignore `title`, `desc`, and `metadata` in these allowed positions, preserving merge node order. Dynamic children (`animate`, `set`, and script) remain unsupported by this static renderer and are not silently executed. Added `filter_descriptive_child_content_test.go` with parser, rendered-pixel equivalence, dynamic-child rejection, and empty-merge validation coverage. Source: [W3C Filter Effects Module Level 1](https://www.w3.org/TR/filter-effects-1/), sections 9.7 and 9.16. Tests authored but not executed.

## Lighting light-source descriptive children (2026-12-16)

Filter Effects Level 1 defines `feDistantLight`, `fePointLight`, and `feSpotLight` as allowing descriptive elements. The lighting primitive parser now accepts `title`, `desc`, and `metadata` within the chosen light source, including arbitrary nested metadata payloads, without changing the lighting parameters. Unsupported dynamic or other child elements remain rejected by this static renderer. Added `filter_lighting_descriptive_light_children_test.go`: parser coverage for all three light-source types, dynamic-child rejection, and point-light rendered-pixel equivalence. Normative source: [Filter Effects Module Level 1, §11](https://www.w3.org/TR/filter-effects-1/#LightSources). Tests authored but not executed.


## Component-transfer numerical follow-up (L94, 2026-12-16)

Added focused regressions for table interpolation endpoints/interior values, discrete bin boundaries and the input value 1, empty/single-entry tables, half-byte rounding and saturation in filterByte, and identity/alpha transfer on near-transparent premultiplied pixels in a non-zero-origin surface. No implementation change was made in this increment because source inspection did not establish a production defect. These tests are committed but have **not** been executed; they do not establish runtime conformance. Next audit the SVG 1.1 defaults and duplicate-channel behavior for feComponentTransfer, then add public Render pixel fixtures for table/discrete and alpha transfer with both filter interpolation spaces.


## Component-transfer render integration (L95, 2026-12-16)

Added public Render pixel oracles for table interpolation, discrete-bin selection, omitted type and omitted-channel identity defaults, last-occurrence-wins behavior for duplicate channel functions, and alpha transfer with re-premultiplication. The fixtures select sRGB filter interpolation so expected channel values can be calculated directly from the SVG transfer equations. These tests are committed but have not been executed or compared with an independent renderer; do not count them as accepted conformance evidence until that validation is recorded.


### SVG protocol coverage — L96: feImage href precedence and child content (2026-12-16)

- Added support for inert `animateTransform` children on `feImage`, as permitted by SVG 1.1 §15.18 / Filter Effects Level 1 §9.15. Static rendering does not evaluate animation. `animateMotion` remains unsupported.
- Corrected `href` / `xlink:href` precedence to depend on whether `href` is present, not whether it contains a non-empty string. The shared selector is used consistently by validation, empty-region checks, execution, and reference-cycle traversal.
- Added Render regressions for accepted inert `animateTransform`, rejection of an unrelated animation child, and explicit empty `href` overriding a valid `xlink:href`.
- Normative references: https://www.w3.org/TR/SVG11/filters.html#feImage and https://www.w3.org/TR/filter-effects-1/#feImageElement.
- Status: source/tests/docs committed; Go execution, vet, and independent-renderer comparison remain outstanding. External resource loading is intentionally unsupported.


## feImage same-document fragment style inheritance (L97, 2026-12-16)

A same-document SVG fragment referenced by `feImage` is rendered using use-element behavior (Filter Effects Level 1 §9.15). The referenced subtree must inherit presentation properties from the referencing feImage host, not from its original DOM parent. Updated the fragment rendering call to use `styleFor(feImage, parent)` as the inherited parent style. Added public Render tests proving that an unstyled referenced rectangle inherits the feImage's fill and that `visibility="hidden"` on feImage suppresses the referenced output. Explicit target declarations continue through the normal style cascade. Normative references: https://www.w3.org/TR/filter-effects-1/#feImageElement and https://www.w3.org/TR/SVG11/struct.html#UseElement. Tests have been authored but not executed; full CSS cascade and shadow-tree behavior remain outside this increment.


### SVG protocol coverage — L98: feImage fragment style cascade and visibility (2026-12-16)

Added public Render regression cases for four same-document feImage reference rules: explicit target fill overrides the inherited host fill; target visibility="visible" overrides inherited host hidden; target display="none" remains non-rendering; and target fill="currentColor" resolves through the host's inherited color. These cases use the L97 style handoff and existing styleFor / renderNode machinery, so no production code change was required in L98. The tests are committed but have not been executed or compared against an independent renderer. This is targeted evidence for these properties only, not proof of full CSS cascade, shadow-tree, symbol-instancing, or viewport conformance.


### SVG protocol coverage — L99: feImage inherited paint properties (2026-12-16)

Added Render regressions for `fill-opacity` and the inherited `stroke` / `stroke-width` properties on a same-document feImage fragment. These exercise the L97 inherited style context and existing style application without changing production code. Filter Effects Level 1 §9.15 lists these as feImage presentation attributes and specifies use-element rendering for same-document references: https://www.w3.org/TR/filter-effects-1/#feImageElement. The tests are committed but have not been executed or compared against an independent renderer. The semantics of `display:none` on the feImage primitive itself are deliberately left open for a separate spec audit; this is distinct from `display:none` on the referenced target, already tested in L98.

 
### SVG protocol coverage — L100: feImage display:none (2026-12-16)

The filter execution loop now skips primitives whose computed `display` is `none`. The skipped primitive does not allocate an output surface, does not publish a `result`, and does not replace the preceding current input. Added a public Render regression with an input-independent blue feFlood followed by a hidden same-document feImage; the visible output must remain blue. The distinction is grounded in SVG 2 Rendering Model §3.2.3: display:none removes normally rendered elements from the rendering tree but does not make an element unreferenceable; Filter Effects Level 1 lists display as an feImage presentation attribute. Structural validation remains strict even for skipped primitives. Test execution and independent-renderer comparison are still pending.


### SVG protocol coverage — L101: feImage opacity compositing (2026-12-16)

The feImage `opacity` presentation property is now treated as primitive-level compositing, not inherited style. Same-document fragment descendants inherit paint properties from the feImage host, while the opacity field is reset before rendering the referenced subtree. The completed feImage surface is then scaled once, including premultiplied color channels and alpha, before it enters the filter primitive chain. This prevents overlapping descendants from receiving repeated opacity. Added a Render regression for overlapping opaque shapes in a referenced group. Test execution and independent renderer comparison remain pending.


### SVG protocol coverage — L102: feImage symbol instancing (2026-12-16)

Same-document feImage references whose target is a `symbol` now create a temporary SVG viewport instead of attempting to paint the non-rendering symbol node directly. The instance viewport uses the feImage primitive's x/y/width/height; the symbol's viewBox and preserveAspectRatio are retained for descendant coordinate mapping. Added a public Render test for viewport scaling and clipping. This is an initial compatibility implementation; exact SVG 1.1 sizing and alignment semantics, inherited style edge cases, nested use chains, and combined reference-depth behavior remain under audit. Tests have not yet been executed.


### SVG protocol coverage — L103: symbol nested use and reference cycles (2026-12-16)

Confirmed that a feImage-instantiated symbol is traversed as an SVG viewport and its descendants enter the ordinary use-element rendering path. Added Render regressions for a symbol containing a use reference and for a self-referential use subtree. The static renderer suppresses the recursive use edge and returns a bounded transparent result. Existing active-reference depth accounting includes active feImage and use entries. Runtime tests remain pending; this is implementation-level coverage, not a claim of full SVG 1.1 conformance.


### SVG protocol coverage — L104: symbol preserveAspectRatio

Added a regression for a referenced symbol with a non-square viewBox fitted into a square feImage instance viewport using symbol-level `xMidYMid meet`. The assertions distinguish centered painted content from transparent letterbox bands. This covers the current renderer's symbol viewport path only; exact feImage fragment sizing and preserveAspectRatio conformance still require normative comparison and runtime execution.


## Nested SVG viewport protocol increment — public alignment render matrix (2026-12-16)

Added `nested_svg_preserve_aspect_ratio_render_test.go` with public `Render` pixel assertions for all nine `preserveAspectRatio` alignments under both `meet` and `slice`. The non-zero-origin viewBox and off-center painted rectangle expose horizontal letterbox placement for `meet` and vertical crop placement for `slice`, including viewport and painted-content boundaries.

Status: regression authored and committed directly to `main`; Go execution and independent-renderer comparison are pending. No global coverage percentage is inferred.


## Nested SVG viewport protocol increment — default and degenerate semantics (2026-12-16)

Extended `nested_svg_preserve_aspect_ratio_render_test.go` with complete pixel-buffer equivalence checks for default `xMidYMid meet`, `preserveAspectRatio="none"` ignoring `meet`/`slice`, and `preserveAspectRatio` being ignored when no `viewBox` is present. Added transparent-output checks for nested SVG viewports with zero width or zero height.

Status: authored and committed directly to `main`; local Go execution and independent renderer comparison remain pending. No global SVG coverage percentage is inferred.


## Nested SVG viewport protocol increment — viewBox negative/zero extent semantics (2026-12-16)

Added public `Render` tests for negative and zero `viewBox` width/height. Negative extents must cause the `viewBox` to be treated as absent, while zero extents disable rendering of the nested SVG element. These semantics follow SVG 2 Coordinate Systems §8.6: https://www.w3.org/TR/SVG/coords.html#ViewBoxAttribute.

Status: tests authored and committed directly to `main`; local execution and independent-renderer comparison remain pending. No global SVG coverage percentage is inferred.


## SVG protocol increment — negative and zero viewBox extents (2026-12-16)

The shared `parseViewBox` implementation now distinguishes negative from zero extents per SVG 2: negative width/height causes the viewBox to be treated as absent; a zero width/height keeps the viewBox present but disables rendering of that SVG element. Both root and nested SVG paths have regression coverage (`engine_viewport_test.go` and `nested_svg_preserve_aspect_ratio_render_test.go`).

Status: implementation and regression tests committed directly to `main`; Go execution and independent-renderer comparison are pending. This is a targeted normative correction, not a global conformance percentage.


## SVG protocol increment — preserveAspectRatio none + meetOrSlice (2026-12-16)

The parser now accepts `none meet` and `none slice` and ignores the optional mode, rather than rejecting these syntactically valid forms. Invalid mode tokens continue to be rejected. SVG 2 §8.7 explicitly states that the optional meetOrSlice value is ignored for `none`: https://www.w3.org/TR/SVG/coords.html#PreserveAspectRatioAttribute.

Status: implementation committed directly to `main`; regression tests exist but have not been executed.


## SVG protocol increment — preserveAspectRatio none semantics across image/feImage/Pattern (2026-12-16)

The optional meetOrSlice token is now consistently ignored for `align=none` in root/nested SVG, image, feImage and Pattern processing. Added image and feImage pixel-equivalence tests for `none meet` and `none slice`; Pattern validation tests now classify those values as valid.

Normative basis: SVG 2 §8.7 https://www.w3.org/TR/SVG/coords.html#PreserveAspectRatioAttribute.

Status: code, tests and docs committed directly to `main`; Go execution and reference-renderer comparison remain outstanding. The legacy `defer` keyword remains a separate compatibility audit item.


## SVG protocol increment — legacy preserveAspectRatio defer boundary (2026-12-16)

Added raster equivalence regressions for `image` and `feImage`: `defer xMidYMid meet` must produce the same output as `xMidYMid meet` when the referenced content is raster. Documented the explicit gap: embedded SVG references and SVG 1.1's special image-to-referenced-SVG `preserveAspectRatio` inheritance are unsupported; SVG 2 removes the legacy `defer` keyword.

The decoder currently accepts embedded PNG/JPEG/GIF data URIs only and rejects external resources. Tests are committed but not executed.


## SVG protocol increment — embedded SVG image boundary (2026-12-16)

`data:image/svg+xml` now receives an explicit unsupported-resource error, with a regression confirming no decoded image, release callback, or temporary pixel reservation escapes rejection. This is a documented limitation, not a conformance claim.

Embedded SVG rendering is deferred until a shared render-scoped resource context can enforce cumulative input, pixel, surface, nesting-depth, and recursion/cycle limits. The future implementation must isolate the referenced document's ID namespace and apply SVG 2 image rules: the referenced root's own `preserveAspectRatio` is ignored/treated as `none`, while the referencing image controls fitting and clipping.

Tests are committed but not executed.


## SVG protocol increment — intrinsic aspect ratio groundwork (2026-12-16)

Implemented a standalone SVG 2 intrinsic aspect-ratio calculator for embedded SVG root metadata. Absolute width/height take precedence; otherwise a valid viewBox supplies the ratio. Percentage/auto/missing dimensions are excluded from intrinsic-dimension calculation, and malformed or zero/negative extents yield no ratio.

This helper is not yet connected to embedded SVG rendering. image/svg+xml remains explicitly unsupported until the shared secure subresource pipeline is implemented. Regression tests are committed but not executed.


## SVG protocol increment — embedded SVG resource guard groundwork (2026-12-16)

Added render-budget primitives for cumulative embedded SVG bytes (16 MiB), active resource cycle detection, and maximum nested SVG depth (16). Release callbacks are idempotent and stack cleanup is test-covered. These are groundwork only and are not yet connected to image decoding/rendering; data:image/svg+xml remains unsupported.


## SVG protocol increment — shared-budget document rendering seam (2026-12-16)

The renderer now exposes an internal `renderTreeWithBudget` entry point for rendering a separate SVG document with a caller-owned resource budget. Document-local IDs, gradients, patterns, viewport and background state are isolated and restored; aggregate temporary-surface and embedded-resource accounting is shared. Regression coverage is added but not executed. This status was superseded by the secure embedded-SVG support increment below.


## SVG protocol increment — secure embedded SVG images (2026-12-16)

`image` now accepts base64 `data:image/svg+xml` resources. The SVG is parsed as a separate document and rendered through the shared-budget renderer. Child document IDs/gradients/patterns/viewport/background remain isolated; temporary pixels and aggregate embedded-source bytes are budgeted. The child root `preserveAspectRatio` is treated as `none`; its intrinsic aspect ratio controls a bounded raster (maximum side 1024), with the target image rectangle used when the child has no intrinsic ratio.

Nested `image` and `feImage` elements are rejected to enforce the current secure-static boundary. External URLs and filesystem references remain unsupported. DTD/directives are rejected by the XML parser. Tests cover successful rendering, intrinsic sizing precedence, ignored root `preserveAspectRatio`, target-viewport fallback sizing, the `drawSVGImage` path, pixel output, release, malformed XML, nested `image`/`feImage` rejection, and byte-budget overflow. They are present but have not been run. This is partial embedded SVG support, not full SVG secure-mode conformance.


## SVG protocol increment — embedded SVG resource cleanup (L105, 2026-12-16)

Added `embedded_svg_resource_cleanup_test.go` to check embedded SVG resource accounting at both failure and success boundaries:

- malformed child XML releases the reserved source bytes and unwinds the active-reference stack;
- nested `image` and `feImage` rejection leaves no source-byte, pixel, or reference-stack reservation behind;
- raster pixel-budget exhaustion restores the caller's prior pixel count and releases source-byte/depth state;
- successful decoding releases source bytes and the reference stack after rasterization, while retaining the raster pixel reservation until the caller invokes the release callback;
- repeated release does not underflow the temporary-pixel accounting.

Status: tests committed directly to `main`, but not executed. These are lifecycle regression assertions, not independent-renderer evidence or a claim of full embedded-resource conformance. External URL/filesystem resolution and nested image/feImage inside embedded SVG remain intentionally rejected.


## SVG protocol increment — embedded SVG data-URI MIME boundaries (L105, 2026-12-16)

Added regression coverage for:
- case-insensitive `IMAGE/SVG+XML` media type with a `charset` parameter and terminal `;base64` marker;
- malformed base64 payload rejection without retained source-byte, pixel, or reference-stack accounting;
- deterministic rejection of percent-encoded SVG data URIs, preserving the explicit base64-only embedded-SVG profile.

Status: tests committed directly to `main`, not executed. This records MIME/parser boundary behavior only; it does not establish complete RFC 2397 data-URI support or SVG image conformance.


## SVG protocol increment — embedded SVG as feImage source (L105, 2026-12-16)

The `feImage` data-URI path now accepts `image/svg+xml` and reuses the secure embedded-SVG decoder. This covers SVG-in-filter image sources without introducing network or filesystem access. The embedded document remains isolated and nested `image`/`feImage` references are rejected. Added tests cover decoding and pixel output, release of temporary resources, validator acceptance, nested-reference rejection, and complete `Render` integration.

Status: implementation and regression tests committed; execution is pending. A known sizing follow-up remains: when the embedded SVG has no intrinsic ratio, the fallback should use the actual feImage primitive subregion dimensions, not a neutral 1:1 ratio. This increment is partial feImage coverage, not a claim of complete Filter Effects conformance.


## SVG protocol increment — feImage embedded SVG fallback sizing (L105, 2026-12-16)

The `feImage` SVG data-URI decoder now derives fallback sizing from the computed primitive subregion instead of a hard-coded 1:1 viewport. Intrinsic width/height and viewBox ratios remain authoritative when present. Regression coverage checks a ratio-less 8:4 primitive region, an intrinsic 3:2 viewBox, and an end-to-end `feImage` render. Tests are committed but not executed; this is a targeted sizing correction, not full feImage conformance.

### feImage preserveAspectRatio regression matrix (2026-12-16)

Added tests for default centered `meet`, centered `slice`, `none` stretching, top-left aligned `meet`, and invalid alignment/mode/token values. Tests validate both visible samples and transparent areas in the primitive output. Execution is pending; these cases improve coverage but do not establish complete Filter Effects conformance.

### feImage primitive region offset/clipping matrix (2026-12-16)

Added tests for non-zero `x/y` placement, partial clipping where the primitive extends beyond the destination, preservation of pixels outside the clipped area, and empty/zero-area primitive rectangles. These cases cover raster placement boundaries, not all SVG filter region semantics. Execution is pending.

### feImage primitiveUnits coverage addition (2026-12-16)

Added an integration test for embedded SVG `feImage` with `primitiveUnits="objectBoundingBox"`, covering percentage-based primitive `x`, `y`, `width`, and `height` and confirming the resulting region relative to a non-origin target rectangle. This is one focused combination, not complete coverage of all unit/transform combinations. Execution is pending.

### feImage userSpaceOnUse negative-coordinate coverage (2026-12-16)

Added two primitive-region unit tests for negative `x/y`, fractional `x/y/width/height`, outward integer-bound conversion, and filter-region clipping. One case retains negative coordinates inside a negative-origin viewport; another clips the negative edge at the filter region boundary. This does not establish full `feImage` coordinate conformance. Tests are pending execution.

### feImage percentage precision coverage

Added a unit case for fractional percentage primitive bounds on a 101×83 viewport, covering separate horizontal/vertical percentage bases and outward rounding of the transformed region. This supplements integer-percentage cases; it does not cover every transform/unit combination. Execution is pending.

### feImage transformed objectBoundingBox coverage

Added a regression case combining object-relative percentage bounds with a non-uniform scale, skew, and translation matrix. The case checks the transformed axis-aligned bounds and outward rounding. It does not yet establish full SVG filter conformance for arbitrary transforms; execution is pending.

### feImage transformed region follow-up

Corrected the combined non-uniform-scale/skew expected bounds using all four corners, and added a 90-degree rotation case for object-relative percentage subregions. These remain geometry-level tests; runtime verification is pending.


### feImage objectBoundingBox range coverage (L111, 2026-12-16)

Added filter_feimage_object_bbox_out_of_range_test.go with a public-Render regression for negative and greater-than-100% feImage primitive-region values under primitiveUnits="objectBoundingBox". The fixture verifies that x/y/width/height are interpreted as unrestricted fractions of the target bounding box and that the resulting raster is clipped by the filter region rather than clamped to the unit box.

Normative basis: SVG 2 Coordinate Systems §8.11 states that objectBoundingBox values may be less than zero or greater than one: https://www.w3.org/TR/SVG/coords.html#ObjectBoundingBoxUnits.

Status: authored and committed to main; Go execution and independent-renderer comparison are pending. This is one range-boundary regression, not complete feImage or SVG protocol coverage.


### Transformed out-of-range objectBoundingBox primitive regions (L112, 2026-12-16)

Added `filter_primitive_object_bbox_out_of_range_transform_test.go`. The geometry-level test covers negative offsets and extents above 100% with `primitiveUnits="objectBoundingBox"` under quarter-turn and skew affine transforms. It checks exact device-space bounds for the transformed expanded region.

Normative basis: SVG 2 objectBoundingBox units establish a supplemental transform mapping the unit square to the applicable element's bounding box, and permit fractions below zero or above one: https://www.w3.org/TR/SVG/coords.html#ObjectBoundingBoxUnits. Filter Effects defines `primitiveUnits` as the coordinate system for primitive lengths and primitive subregions: https://drafts.csswg.org/filter-effects/#element-attrdef-filter-primitiveunits.

Status: geometry-level regression authored and committed to `main`; execution and full public-render pixel parity remain pending. This is not complete transformed feImage conformance.


### Transformed objectBoundingBox input-subregion defaults (L113, 2026-12-16)

Extended `filter_primitive_object_bbox_out_of_range_transform_test.go` with a partial primitive-region default test under a quarter-turn target transform. It supplies only `x`; `y`, `width`, and `height` must be inherited by inverse-mapping the device-space input subregion through the target transform and objectBoundingBox mapping. The input subregion deliberately extends beyond the target bounding box. Expected device-space bounds validate the result.

Status: geometry-level regression authored and committed to `main`; Go execution remains pending. Public-Render pixel coverage and named-result propagation remain open.


### Public Render: rotated out-of-range objectBoundingBox feImage (L114, 2026-12-16)

Added `filter_feimage_object_bbox_rotated_render_test.go`. The test exercises the public `Render` API with an embedded SVG data URI, negative objectBoundingBox x/y percentages, width/height above 100%, and a quarter-turn transform on the filtered target. Pixel assertions cover both halves of the embedded source image and transparent pixels beyond the expanded primitive region.

Status: authored and committed to `main`; execution and independent renderer parity remain pending. Skew/non-uniform-scale public rendering and multi-primitive propagation remain open.


### Public Render: skewed out-of-range objectBoundingBox feImage (L115, 2026-12-16)

Added `filter_feimage_object_bbox_skew_render_test.go`, covering an embedded SVG data URI used by feImage with negative x/y percentages, width/height greater than 100%, and a skewed target transform. Pixel checks cover both source colors and transparent samples outside the transformed region.

Evidence status: test authored and committed; execution and independent renderer parity have not yet been established. Non-uniform scale remains to be covered.


### Public Render: non-uniformly scaled out-of-range objectBoundingBox feImage (L116, 2026-12-16)

Added `filter_feimage_object_bbox_nonuniform_scale_render_test.go`. It exercises the public `Render` API with an embedded SVG data URI, negative primitive x/y percentages, primitive width/height greater than 100%, and independent x/y scaling on the filtered target. Pixel checks cover red/blue source placement and transparent samples beyond the scaled region.

Evidence status: authored and committed; execution and independent renderer parity remain outstanding. Together with L114 rotation and L115 skew, this extends the transformed-region regression matrix across three affine cases.


### Named result redefinition and subregion replacement (L117, 2026-12-16)

Added `filter_named_result_redefinition_subregion_render_test.go`. It defines the same `result` name twice using disjoint `feFlood` regions and different colors, then consumes the name from `feColorMatrix`. The expected output is confined to the latest definition's region, proving that result pixels and subregion metadata are both replaced rather than retaining stale bounds.

Evidence status: authored and committed; Go execution and independent renderer parity are pending. Explicit sRGB interpolation avoids relying on implicit color-space defaults for the expected pixel values.


### Multi-input default subregion union (L118, 2026-12-16)

Added `filter_composite_named_input_union_subregion_render_test.go`. Distinct named `feFlood` results occupy disjoint rectangles and feed `feComposite` as `in` and `in2`. The resulting output must retain both rectangles, demonstrating that the default primitive subregion is the union of the two input subregions rather than only the most recent input's bounds.

Evidence status: public-render fixture authored and committed; test execution and independent-renderer parity remain pending.


### feBlend multi-input default region union (L119, 2026-12-16)

Added `filter_blend_named_input_union_subregion_render_test.go`. Two named inputs occupy disjoint regions and feed `feBlend`; expected pixels in both regions are retained while the exterior remains transparent. This provides public-render coverage parallel to the `feComposite` union case.

### feTile named input source subregion (L120, 2026-12-16)

Added `filter_tile_named_result_subregion_render_test.go`. `feTile` consumes a named one-pixel result while a later named result occupies a different location and has a different color. The repeated output must use the selected named result, not the latest current surface. Execution and renderer parity remain pending.


### feMerge multi-input region union (L121, 2026-12-16)

Added `filter_merge_named_input_union_subregion_render_test.go`. Two named inputs occupy disjoint rectangles and are supplied through distinct `feMergeNode` elements. The expected result retains both input colors while the exterior remains transparent, covering merge-node region union through public `Render`.

### Chained named-result subregion propagation (L122, 2026-12-16)

Added `filter_named_subregion_primitive_chain_render_test.go`. A bounded named result passes through two `feColorMatrix` primitives with new result names, then participates in a two-input composite. The output checks that its original subregion is propagated through each stage and included in the final union. Execution and reference-renderer parity remain pending.


### Explicitly empty named result (L123, 2026-12-16)

Added `filter_empty_named_result_no_current_fallback_render_test.go`. A zero-width `feFlood` defines an empty named result; later primitives move `CURRENT` to a visibly different region before `feComposite` consumes the empty result and a separate named input. The expected output excludes the intervening current region. This covers the semantic difference between a defined empty result and an unresolved result reference.


### feDisplacementMap dual-input default region (L124, 2026-12-16)

Added `filter_displacement_map_input_union_subregion_test.go`. One test verifies that the default primitive region is the union of disjoint named `in` and `in2` regions. A second verifies that an explicitly empty named first input does not erase the non-empty second input's region. These are focused resolver tests; public-render sampling coverage is still outstanding.


### Mixed empty/non-empty multi-input regions (L125, 2026-12-16)

Added `filter_multi_input_empty_peer_subregion_test.go`. Table-driven cases verify that `feBlend`, `feComposite`, `feDisplacementMap`, and `feMerge` preserve a non-empty named input's region when another defined input has an empty region. An unresolved-name case verifies fallback to `CURRENT` remains distinct from a defined empty result. This directly tests the shared default-region resolver.


### CSS Color 4 predefined color-space expansion (L126, 2026-12-16)

Expanded `color()` parsing with `display-p3-linear`, `prophoto-rgb`, `xyz-d50`, `xyz-d65`, and the `xyz` D65 alias. Added the ProPhoto RGB transfer function and D50 connection-space conversion, plus XYZ D50-to-D65 adaptation and conversion to sRGB. The existing shared alpha and final clipping path is retained.

Added `color_css4_additional_spaces_test.go` for linear Display-P3, ProPhoto RGB output and transfer toe, D50/D65 white points, XYZ aliasing, alpha, clipping, and malformed/unsupported values.

Evidence status: implementation and regression tests committed directly to `main`; test execution and independent renderer comparison remain pending. Output is still reduced to clipped 8-bit sRGB, so this increment is not full CSS Color 4 color-management conformance. System colors and missing-component metadata remain open.


### CSS Color 4 missing components in direct rendering (L127, 2026-12-16)

Aligned concrete color parsing with CSS Color 4 §4.4: explicit `none` RGB/XYZ components resolve to zero for direct rendering, and modern slash alpha `/ none` resolves to zero opacity. Legacy comma-separated `rgba(..., none)` remains invalid. Added coverage in `color_css4_additional_spaces_test.go`.

Evidence status: code and tests committed; Go execution and WPT/reference-renderer comparison remain pending. Missing-component metadata is not preserved for interpolation/serialization, and system colors remain unsupported pending an explicit color-scheme context.




### Filter, mask, and clip integration follow-up (L243, 2026-12-16)

Added public-render regression coverage combining filter-generated partial alpha, alpha-mask coverage, and ClipPath clipping on one target. The same increment compares default linearRGB and explicit sRGB Gaussian-blur edge output, requiring identical alpha coverage and the expected encoded-channel difference.

Evidence status: test source committed directly to `main`; local Go execution and independent SVG renderer parity are still pending. This integration slice does not close the broader Filter Effects, masking, or clipping conformance matrices.




### mask-type presentation attribute and inline style (L244, 2026-12-16)

Added `mask_type_presentation_style_cascade_render_test.go`. Public-render pixel vectors verify opaque-black mask behavior for the presentation attribute and inline style overrides in both alpha/luminance directions.

Scope limitation: this verifies the current inline-style-over-presentation-attribute resolution path only. It does not imply stylesheet selector/cascade support or complete CSS-wide keyword/inheritance conformance. Runtime execution and independent renderer comparison remain pending.




### Mask region negative offsets and oversized extents (L245, 2026-12-16)

Added `mask_region_negative_oversized_bounds_render_test.go`. Public-render assertions cover negative/oversized objectBoundingBox region values and a userSpaceOnUse region whose negative origin and finite width partially clip a target.

Scope limitation: these are focused boundary vectors only; percentage precision, transforms, omitted-dimension defaults, and full coordinate-system combinations remain open. Test execution and independent renderer parity are pending.




### userSpaceOnUse percentage mask region on non-square viewport (L246, 2026-12-16)

Added `mask_region_user_space_percentage_viewport_test.go`. A 40×20 viewport verifies that userSpaceOnUse x/width percentages use viewport width and y/height percentages use viewport height; pixel samples assert clipping on each side of the region.

Scope limitation: one axis-basis regression only. Transformed targets, fractional rounding, defaults, and independent renderer comparison remain outstanding. Test execution is pending.




### userSpaceOnUse mask region with translated target (L247, 2026-12-16)

Added `mask_region_user_space_target_translation_render_test.go`. Public-render pixel assertions exercise a finite userSpaceOnUse mask region on a translated target and check overlap, clipping beyond the transformed region, and absence at the original untransformed position.

Scope limitation: translation only; non-uniform scale, rotation, nested transforms, fractional edge rounding, and independent renderer parity remain outstanding. Test execution is pending.




### userSpaceOnUse mask region with non-uniform target scale (L248, 2026-12-16)

Added `mask_region_user_space_nonuniform_scale_render_test.go`. Public-render samples check a finite userSpaceOnUse region under target translation plus non-uniform scaling, including inside, clipped, and untransformed-source locations.

Open issue from source audit: transformed region corners are reduced to an axis-aligned device-space rectangle. Rotated-region semantics therefore need a dedicated regression before conformance can be claimed. Test execution and independent renderer comparison are pending.




### Rotated userSpaceOnUse mask region quadrilateral (L249, 2026-12-16)

Added `mask_region_user_space_rotation_quadrilateral_render_test.go` and corrected `engine.go`: transformed mask-region inclusion now uses the inverse composed region matrix at pixel centers instead of treating the axis-aligned transformed-corner bounds as the actual region. The AABB is retained only for early rejection. This prevents coverage from leaking into corners outside a rotated/skewed region.

Evidence status: production change and public-render regression committed. Test execution and independent SVG renderer parity are pending; fractional-edge antialiasing remains open.




### Fractional userSpaceOnUse mask-region edge coverage (L250, 2026-12-16)

Added `mask_region_user_space_fractional_edge_coverage_render_test.go`. Pixel checks cover fully included/excluded locations and fractional boundary pixels at approximately 3/4 alpha. Updated `engine.go` to use a 4×4 subpixel grid, inverse-transforming sample points into the normalized mask region and multiplying mask alpha by estimated pixel coverage.

Scope limitation: fixed-grid supersampling is approximate; analytical coverage, reference-renderer parity, nested transforms, and performance measurement remain outstanding. Tests are committed but not executed.




### Nested transforms and rotated non-square userSpaceOnUse mask regions (L251, 2026-12-16)

Added `mask_region_user_space_nested_transform_render_test.go` for ancestor-plus-target translation composition and `mask_region_user_space_rotated_non_square_render_test.go` for a rotated 8×3 region with an AABB-versus-quadrilateral distinction.

Updated `engine.go` to use the shared scale-normalized affine inverse helper for subpixel region membership instead of a duplicated direct determinant formula. This is source-level coverage only; test execution, independent renderer parity, skew, and performance measurements remain pending.




### Skewed userSpaceOnUse mask region and affine inverse stability (L252, 2026-12-16)

Added `mask_region_user_space_skew_inverse_stability_test.go`. Its public-render case checks `skewX(30)` region membership against the actual quadrilateral rather than its AABB. Its numerical cases exercise inverse round trips for a highly anisotropic finite matrix and a nearly singular but invertible matrix.

No runtime pass is claimed: Go tests and independent renderer parity remain pending. The 4×4 boundary coverage is still approximate.




### Non-commuting nested transforms and bounded mask-region loops (L253, 2026-12-16)

Added `mask_region_user_space_noncommuting_transform_equivalence_test.go`, comparing nested ancestor `translate + rotate` and target `skewX` against the equivalent composed affine matrix through public `Render`.

Optimized `engine.go` to limit mask-region coverage and final masked compositing loops to the clipped transformed-region rectangle. This avoids full-destination pixel scans for those two stages; intermediate surfaces remain destination-sized. Runtime test execution, external renderer parity, and measured benchmark results are still pending.




### Bounded userSpaceOnUse mask intermediate surfaces (L254, 2026-12-16)

The Mask target and mask intermediates now allocate only the clipped transformed region rectangle, preserving its non-zero device-space origin. Added `mask_region_user_space_bounded_surface_render_test.go` for non-zero-origin inside/outside pixel checks and `mask_region_user_space_benchmark_test.go` for a 512×512 canvas with a 16×16 mask and allocation reporting.

The benchmark and tests are committed but not run. No measured performance claim or independent renderer parity result is available yet.




### Rotated/skewed bounded Mask with nested SVG viewport (L255, 2026-12-16)

Added a public-render equivalence regression for nested translate/rotate and skew transforms versus a single composed matrix. The Mask content contains a nested SVG viewport with opacity, exercising descendant rendering on a bounded intermediate surface with a non-zero origin.

Test source is committed but has not been executed. Filter/clip descendant parity and independent renderer comparisons remain open.




### Nested ClipPath and Filter inside bounded Mask (L256, 2026-12-16)

Added a Render-level regression with a userSpaceOnUse Mask at a non-zero origin, a clipped group, and an feOffset-filtered child rectangle. Assertions cover visible shifted content inside the clip and transparent pixels outside the clip and Mask region. No production code changed in this increment. Test execution and independent renderer parity are pending.


### Filter primitive region dependency analysis (L265–L266, 2026-12-16)

Added analysis-only composition of Filter Region and Primitive Subregion clipping with reverse filter dependency propagation. Per-primitive defaults now follow current and named result regions in renderer execution order; upstream producer requests are clipped to their own output subregions. Regression cases cover empty intersections, named-result chains, independent named producers feeding `feMerge` and `feBlend`, and the distinct omitted `in`/`in2` defaults, alongside existing coordinate-unit, percentage, transform, and fractional-region coverage.

This is analysis/test coverage only. It is not evidence of complete SVG filter conformance or production allocation optimization. Go tests and independent-renderer comparisons remain pending.


### CSS URL function tokenization (2026-12-16)

Added a shared CSS `url()` tokenizer used by local resource references and SVG 2 paint-server fallbacks. It handles case-insensitive function names, quoted and unquoted targets, CSS escapes (including hexadecimal escapes and escaped closing parentheses), and rejects malformed function boundaries, invalid unquoted whitespace, empty fragments, and external URLs in local-resource lookup.

`parseSVGPaintReference` now consumes the same tokenized function result while retaining unresolved external IRIs for explicit SVG 2 fallback paint handling. Focused source tests cover local fragment extraction, malformed/external local-resource references, and paint fallback parsing.

Evidence status: implementation and tests are committed directly to `main`; local Go execution and independent renderer comparison have not been performed. The next audit must exercise the shared parser through Marker, ClipPath, Mask, Filter, and paint-server rendering paths, and compare CSS escape/URI edge cases with the selected SVG/CSS normative profile. This does not claim complete CSS Syntax or URL Standard conformance.


### CSS URL resource integration matrix — initial slice (2026-12-16)

Added public-render fixtures that route the shared URL tokenizer through Marker, ClipPath, Mask, and Filter references. Marker and ClipPath cases include quoted/case-insensitive URL functions and hexadecimal CSS escapes; Mask and Filter cases cover quoted/case-insensitive URL functions. Pixel assertions check visible/clipped output rather than parser acceptance alone.

Evidence status: these fixtures are committed source-level regressions only. They have not been executed locally and have not been compared with an independent SVG renderer. Gradient/Pattern URL references, CSS URL escapes with non-ASCII code points, malformed function behavior through each resource consumer, and reference fallback composition remain to be audited.


### CSS URL tokenizer — Gradient and Pattern paint-server integration (2026-12-16)

Added public `Render` regressions for Gradient and Pattern paint-server references. Each resource is exercised with both a quoted, case-insensitive `URL()` function and a hexadecimal CSS escape in the local fragment identifier. Pixel assertions verify gradient endpoint colors and Pattern tile repetition/transparency.

This completes the first source-level integration slice across Marker, ClipPath, Mask, Filter, Gradient, and Pattern consumers. The tests are committed but not executed in this environment. Remaining work includes a broader malformed/escaped-reference cross-product, SVG 2 paint fallback rendering cases, wrong-target behavior for each consumer, URI normalization decisions, and independent renderer comparison.


### SVG 2 unresolved paint-server fallback rendering (2026-12-16)

Added `url_reference_paint_fallback_render_test.go` with public-render checks for a missing local paint server, an unsupported external paint server, and a quoted/case-insensitive URL with an explicit hexadecimal color fallback. Pixel assertions verify that the specified fallback paint is actually rendered, not merely accepted by the URL parser.

The cases cover fallback application for unresolved references only. They do not establish external document loading, URI fetching, or complete SVG 2 paint grammar conformance. Test execution and independent renderer comparison remain pending.


### CSS URL escaped newline and hexadecimal escape terminators (2026-12-16)

Extended quoted CSS URL string parsing to consume escaped LF, CR, CRLF, and form-feed line continuations without adding characters to the target. Hexadecimal escapes now consume CRLF as one optional whitespace terminator, matching CSS newline tokenization. Added parser regressions for quoted LF/CRLF continuations and a hexadecimal escape followed by CRLF.

These changes refine CSS Syntax token handling; they do not constitute a complete CSS tokenizer or URL Standard implementation. Runtime test execution and independent browser comparison remain pending.


### SVG 2 paint fallback grammar boundaries (2026-12-16)

Added parser regressions for omitted fallback, `none`, `currentColor`, hexadecimal colors, CSS-wide keywords used incorrectly as URL fallback tokens, multiple fallback tokens, and trailing `!important` text. The tests also distinguish whitespace-only omitted fallback from an invalid fallback token. Added a public-render regression asserting that an unresolved paint-server URL with explicit `none` fallback produces no paint (transparent output).

These are focused grammar and rendering cases, not a complete CSS cascade or SVG 2 paint grammar conformance claim. The Go tests have not been executed locally; independent renderer comparison remains pending.


### URI percent-encoded fragment identifiers (2026-12-16)

The shared fragment-identifier decoder now applies URI percent-decoding after CSS `url()` tokenization for local fragment references. It uses path-style decoding (so literal `+` remains plus), rejects malformed percent triplets and invalid UTF-8, and is used by both gradient-reference parsing and SVG 2 paint-server parsing. Added unit cases for encoded hyphens, UTF-8 identifiers, plus signs, encoded spaces/slashes/percent signs, malformed escapes, and invalid UTF-8. Added a public-render regression using an encoded hyphen in a gradient ID.

The CSS quoted-string tokenizer regression fixture was also checked: the Go raw-string input contains literal quote characters, not backslash-plus-quote sequences. Percent-decoding is deliberately separate from CSS escape processing. Other URI-bearing attributes and non-gradient resource lookups still require an audit before this behavior can be called universal.


### Same-document URI href normalization (2026-12-16)

Added `parseSVGLocalFragmentReference` for same-document URI-valued attributes. It trims XML attribute whitespace, requires a local `#fragment`, and does not strip quote characters (XML attribute delimiters are not part of the parsed value), applies the shared URI percent-decoder, preserves literal plus signs, and rejects malformed escapes/invalid UTF-8. This is intentionally distinct from the CSS `url()` tokenizer.

Wired it into both `use` resolution paths (including geometry bounds and background-filter dependency traversal), Gradient `href` inheritance, and Pattern `href` templating. Added parser tests and render/inheritance regressions for percent-encoded `use`, Gradient, and Pattern references. Other URI-bearing attributes such as filter primitive `feImage` and image `href` still require separate syntax-aware review.


### feImage fragment URI decoder consolidation (2026-12-16)

The `feImage` same-document fragment path now delegates to the shared strict URI fragment decoder used by Gradient, Pattern, `use`, and SVG 2 paint-server references. This aligns malformed-percent and invalid-UTF-8 rejection while preserving literal plus signs. Added invalid UTF-8 coverage and a public render regression for a percent-encoded `feImage` target ID.

The XML href parser was tightened to treat its input as an already-parsed attribute value: quote characters are not silently stripped. A quote-wrapped value is therefore rejected rather than accepted as if quotes were part of a valid URI reference. Ordinary SVG `image` remains on its separate image-resource decode path; it was not incorrectly routed through element-fragment lookup.


### Wrong-target-type reference behavior matrix (2026-12-16)

Added public-render regressions for cross-resource type mismatches. The tests codify the renderer's current per-feature policy rather than imposing one generic rule: a non-ClipPath target supplied to `clip-path` is ignored and the original element renders; a non-Mask target supplied to `mask` returns `ErrUnsupportedElement`; a non-Filter target supplied to `filter` returns `ErrUnsupportedElement`. Existing focused suites already cover Gradient href targets, Pattern href targets, and invalid Marker references. The full matrix still needs broader wrong-type permutations and execution under Go tests.


### Wrong-target-type matrix expansion (2026-12-16)

Expanded the public-render matrix with two additional cases: a local fragment that resolves to an ordinary rectangle is not a paint server, so an explicit SVG 2 paint fallback is used; and a `use` reference to a Gradient definition produces no rendered pixels and does not crash. These tests capture current renderer behavior and should be checked against the normative SVG element-instantiation and paint fallback rules before claiming full conformance.

## L321 — feImage data URI scheme normalization (2026-12-16)

Fixed a validation/execution mismatch: feImage validation accepted the case-insensitive data: URI scheme, while execution recognized only lowercase data:. Execution now uses the shared isSVGDataURI helper. Added a public-render regression in the existing filter_image_test.go for lowercase, uppercase, and mixed-case scheme spellings.

Evidence status: implementation and test source committed, not executed. Independent renderer comparison remains pending. This is a narrow URI-scheme correction, not complete feImage or image-resource URI conformance. Next audit scheme normalization and URI decoding consistently across ordinary image, feImage, and same-document references.

### feImage data URI scheme audit across duplicated execution variants (2026-12-16)

Extended L321 after a source-wide scan found seven remaining duplicated feImage execution branches still using case-sensitive strings.HasPrefix(href, "data:"). Replaced all seven with the shared case-insensitive isSVGDataURI helper. The existing table-driven public-render regression stays in filter_image_test.go; no extra one-case test file was created.

Evidence: all seven source occurrences were changed and committed. Go tests and per-variant runtime coverage remain unverified. Do not count this as complete URI Standard conformance.

### SVG 2 use href precedence in background dependency traversal (2026-12-16)

Fixed a secondary traversal mismatch: containerHasDescendantBackgroundFilter previously fell back to xlink:href whenever href was empty, even when SVG 2 href was explicitly present. It now falls back only when href is absent, matching use geometry and rendering. Added a paired direct regression in the existing background_filter_inputs_test.go covering present-empty href and absent href. This keeps test organization module-based and avoids a new single-case file.

Evidence status: implementation and regression source committed, not executed. This is a narrow SVG 2 href-precedence correction, not complete use/reference conformance.

### SVG image href-over-XLink presence precedence (2026-12-16)

Fixed ordinary image source selection: drawSVGImage previously treated an empty href as absent and incorrectly fell back to xlink:href. It now falls back only when the href attribute is not present. Added a public-render regression to the existing image_element_test.go; existing alternate-prefix XLink-only coverage preserves the valid fallback case.

Evidence status: implementation and test source committed, not executed. This is a narrow href precedence correction, not full image resource URI conformance.

### RFC 2397 data URI metadata case-insensitivity (2026-12-16)

Added decoder-level coverage for lowercase, uppercase, and mixed-case `data:`, image MIME type, and `;base64` marker combinations. The current parser lowercases the complete metadata header before parsing, so this confirms intended case-insensitive behavior without a production code change. Test added to the existing filter_image_decode_formats_test.go; no new test file.

Evidence status: source committed, test execution pending. Does not imply complete RFC 2397 or SVG image URI conformance.


### L325 — strict feImage Base64 payload validation (2026-12-16)

feImage Base64 decoding now rejects embedded CR/LF and non-canonical trailing pad bits via explicit line-break rejection and strict standard Base64 decoding. Regression coverage includes line feed, carriage return, non-zero unused pad bits, invalid padding position, and data after padding. Tests remain consolidated in filter_image_decode_formats_test.go; no new test file.

Evidence status: source and test committed, execution pending. Existing encoded-size, decoded-size, MIME, format, and pixel-budget checks remain unchanged.


### L326 — strict Base64 validation for ordinary SVG image resources (2026-12-16)

Aligned ordinary embedded image decoding with the strict feImage Base64 policy: CR/LF are rejected, raster streams use Strict().NewDecoder, and embedded SVG source uses Strict().DecodeString. Added PNG and SVG regression cases for line breaks and non-zero trailing pad bits in the existing image_element_test.go. No new test file; external resource loading remains disabled.

Evidence status: implementation and test source committed, execution pending.


### L327 — feImage MIME parameter conformance matrix (2026-12-16)

Added feImage coverage for valid MIME parameters before the final ;base64 marker, including uppercase/mixed-case metadata. Both validation and decode are exercised, and temporary pixel budget release is asserted. This mirrors existing ordinary embedded-image MIME-parameter coverage. No production change was needed because the parser already uses mime.ParseMediaType. Test added to existing filter_image_validation_test.go; no new test file.

Evidence status: source committed; test execution pending.


### L328 — feImage literal-plus URI payload handling (2026-12-16)

Added a regression proving that a literal '+' in a percent-encoded feImage data URI remains the plus byte (not a space), using a valid PNG payload and checking resource-budget release. Existing malformed-percent tests remain in the same file. Production already uses url.PathUnescape, which is correct for URI semantics; no production change was required.

Evidence status: test source committed, execution pending.


### SVG image Data URI percent-encoded raster payloads (2026-12-16)

Ordinary SVG `image` raster resources now accept RFC 2397 non-Base64 payloads for PNG/JPEG/GIF. Percent decoding uses URI path semantics, so literal `+` is not converted to a space; malformed escapes and oversized encoded/decoded payloads are rejected. Existing strict Base64 behavior and MIME/decoded-format matching remain in place. No network or filesystem resource loading was added. Embedded `image/svg+xml` documents remain Base64-only in this increment because they use a separately accounted source-byte budget.

Added public-render and malformed-percent regressions to the existing `image_element_test.go`. Implementation and test source are committed but not executed. Independent renderer comparison is pending. This is a narrow ordinary-image Data URI increment, not full image-element URI conformance.


### L330 — percent-encoded embedded SVG document data URIs (2026-12-16)

Embedded `image/svg+xml` data resources now accept both strict Base64 and non-Base64 percent-encoded payloads. Percent-encoded input is bounded before decoding; decoded source bytes are checked against and reserved from the existing embedded-SVG byte budget before XML parsing. Existing nested-image rejection, cycle/reference checks, and raster pixel budget remain unchanged.

Success rendering, malformed-escape rejection, decoded-byte-budget rejection, and resource-release regressions are in the existing `image_element_test.go`; no new test file was added. Source and test are committed, but runtime execution and independent renderer comparison are pending.


### L331 — Data URI MIME metadata regression coverage (2026-12-16)

Added consolidated cases for MIME parameters, media-type case normalization, case-insensitive Base64 marker, and omitted media type. RFC 2397's omitted media type defaults to text/plain; it is not accepted as an image. The existing parser's MIME normalization and parameter handling are now covered by tests in `image_element_test.go`. No production change in this increment; runtime verification pending.


### L332 — feImage Data URI MIME parity (2026-12-16)

Added tests in `filter_image_decode_formats_test.go` for RFC 2397 default text media type rejection, explicit text/plain rejection, MIME parameters, and case variants. Existing `image_element_test.go` covers corresponding ordinary-image behavior. Both paths reject non-image defaults and tests assert pixel-budget cleanup. Decoder implementations remain separate due to different resource limits; shared metadata parsing is a follow-up. Runtime tests pending.


### L333 — Shared Data URI metadata parsing (2026-12-16)

Added shared `parseSVGDataURIHeader` in `image_element.go`. Ordinary `image` and filter `feImage` now use the same parser for scheme, Base64 marker, MIME parameters, normalized media type, and payload extraction. Their decode limits and pixel-budget policies remain separate. Existing tests in `image_element_test.go` and `filter_image_decode_formats_test.go` cover supported MIME variants and rejection of RFC 2397's text/plain default. Runtime test execution pending.


### L334 — Same-document fragment identifier semantics (2026-12-16)

Added tests for percent-decoded fragment IDs (including UTF-8), literal plus handling, malformed and empty fragments, and rejection of non-fragment-only references. Added href/xlink:href precedence regressions, including explicit empty href. Tests remain in `filter_image_decode_formats_test.go`. Runtime verification pending.


### L335 — `<use>` percent-encoded fragment integration (2026-12-16)

Added an end-to-end `<use>` rendering test for percent-encoded punctuation and UTF-8 fragment IDs in the existing `use_test.go`. This complements helper-level fragment decoding cases. Runtime verification pending. A cross-element audit of empty `href` versus `xlink:href` fallback is still required.


### L336 — href / xlink:href precedence audit (2026-12-16)

Audited <use>, <image>, <feImage>, Gradient, and Pattern. Existing implementations consistently choose SVG2 href by attribute presence, with legacy xlink:href fallback only when href is absent. Corrected the <use> test that had encoded the opposite behavior for an explicitly empty href. Runtime verification pending.


### L337 — Empty href precedence: Gradient and Pattern (2026-12-16)

Added tests proving that an explicitly present empty SVG2 href prevents fallback to a valid xlink:href for both Gradient stop inheritance and Pattern tile-content inheritance. The Gradient test inspects the resolved definition; the Pattern test checks rendered transparency. Runtime verification pending.


### L338 — feImage empty href precedence (2026-12-16)

Added a filter integration regression proving that an explicitly present empty `feImage` href is authoritative over a valid `xlink:href`. The test also checks that rejection does not reserve temporary pixels. Combined with existing `<image>` coverage, this extends the href-presence rule to both image resource elements. Runtime verification pending.


### SVG 2 radial-gradient focal-point boundary repeat behavior (2026-12-16)

Implemented the SVG Working Group's radial-gradient edge case: when fr=0, the focal point lies on the outer-circle perimeter, and spreadMethod=repeat, samples in the outward half-plane receive the offset-weighted average of the piecewise-linear gradient stops. The averaging is performed over stop-offset intervals (trapezoidal integration), matching the renderer's linear stop interpolation. Inward samples retain the regular radial-gradient solution.

Added grouped regression coverage in the existing gradient_test.go for several outward positions, the inward control position, and multi-level negative r/fr template inheritance with valid derived overrides. No new test file was added.

Evidence status: implementation and regression source committed; gofmt, Go test execution, vet, and independent-renderer comparison remain unverified. Do not count this as accepted conformance until those checks are run.


### L360 — Gradient stop CSS-wide values and inline declaration cascade (2026-12-16)

Implemented computed-value handling for gradient stop stop-color and stop-opacity: explicit inherit resolves against the gradient definition tree; initial and unset use the non-inherited initial values (black and 1); unspecified values retain those defaults. Stop declarations now consistently use the shared inline-style parser, preserving presentation-attribute precedence, duplicate declaration order, and !important. Percentage stop opacity remains supported and is clamped to [0,1].

Added three parser/render regressions to the existing gradient_test.go; no new test file was created.

Evidence status: implementation and regression source committed on main, not executed. gofmt, focused/full Go tests, vet, and independent renderer comparison remain outstanding. CSS revert / revert-layer remain unsupported because stylesheet origin/layer cascade is not represented. Gradient color-interpolation is the next paint-server audit target (L361).


### L361 — Gradient color-interpolation (2026-12-16)

Implemented the inherited color-interpolation property for linear and radial gradient definitions. The default/initial value is sRGB; explicit linearRGB converts stop RGB channels to linear light for component-wise interpolation and converts the result back to sRGB. Alpha is interpolated independently. auto deterministically selects sRGB. For href templates, the property is computed on the gradient directly referenced by fill/stroke and is not copied from the referenced template.

Added four public-Render regression functions to the existing gradient_test.go, covering midpoint vectors with partial alpha, ancestor inheritance, referencing-element/template boundaries, and CSS-wide/inline declarations. No new test file was created.

Evidence status: implementation and test source committed on main, not executed. gofmt, focused/full Go tests, vet, and independent renderer comparison remain outstanding. Output remains 8-bit sRGB; no full wide-gamut or CSS cascade conformance claim is made.


L361 follow-up: added a radial-gradient public-Render linearRGB midpoint regression to the existing gradient_test.go, confirming the shared interpolation path is exercised by both linear and radial paint servers. Runtime execution remains pending.


### L362 — Duplicate gradient stop offsets (2026-12-16)

Corrected exact-boundary sampling so the last stop in an equal-offset group controls the color at the overlap point, as required by SVG 1.1 / SVG 2. The sampler now advances across all duplicate stops at the exact boundary; adjacent intervals still interpolate from/to the correct first/last stop in the group.

Added two tests to the existing gradient_test.go for interior, first, and last duplicate offsets and samples immediately before/after an interior hard transition. No new test file was created.

Evidence status: source and test committed on main, not executed. Formatting, focused/full Go tests, vet, and independent renderer comparison remain outstanding.


### L363 — Gradient spread and offset boundaries (2026-12-16)

Added grouped regressions for repeat/reflect at exact negative, zero, and positive period boundaries, plus decreasing stop-offset normalization and last-stop ownership at the resulting duplicate boundary. The existing implementation's spread math matched the audited boundary expectations, so no production change was required. All cases are in gradient_test.go; no new test file.

Evidence status: tests committed on main, not executed. Formatting, focused/full Go tests, vet, and independent renderer comparison remain outstanding.


### L364 — Transparent stop interpolation and compositing (2026-12-16)

Confirmed SVG gradient interpolation is per-channel RGBA interpolation in the selected sRGB/linearRGB space, with color channels and opacity interpolated independently (not premultiplied-alpha interpolation). The transparent keyword is transparent black. Existing implementation already follows this model; this increment adds evidence rather than changing production code.

Added four grouped regressions to gradient_test.go: transparent red to opaque lime vectors in both color spaces, zero-alpha RGB retention, transparent-keyword semantics, and public Render source-over composition over white. No new test file.

Evidence status: test source committed on main but not executed. gofmt, focused/full Go tests, vet, and independent renderer comparison remain outstanding; no CI pass is claimed.


### L365 — Alpha-bearing stop-color syntax and computed alpha (2026-12-16)

Added regression coverage for rgba(), modern rgb() slash-alpha, 4-digit hex, and 8-digit hex stop colors. Verified stop-opacity multiplies the stop-color alpha component; the resulting alpha is then interpolated independently from RGB in sRGB and linearRGB. Added currentColor and explicit inherit tests with alpha-bearing computed colors. Four test functions were added to the existing gradient_test.go; no new test file or production code change.

Evidence status: tests committed on main but not executed. GitHub Actions workflow file is configured for main pushes, but no run was returned for the latest test commit. Formatting, focused/full Go tests, vet, and independent renderer comparison remain outstanding.


### L366 — Stop color() spaces and sRGB gamut mapping (2026-12-16)

Added coverage for CSS color(srgb ...) and color(srgb-linear ...) stop colors, verifying transfer conversion to 8-bit sRGB (neutral 0.5 maps to 128 and 188 respectively). Added a Display-P3 red stop test to check conversion/gamut mapping into the renderer's sRGB output. The parser also supports additional Color 4 spaces and Lab-family functions through the shared parseColor path, but those are not all independently covered yet. Two tests added to gradient_test.go; no new test file or production change.

Evidence status: tests committed on main but not executed. Wide-gamut and linear-light source colors are quantized to 8-bit NRGBA at stop parsing; this precision limitation is documented and remains open.


### L367 — Lab-family and HWB stop-color syntax (2026-12-16)

Added gradient stop regressions for lab(), lch(), oklab(), oklch(), and hwb() using the existing shared parser. Neutral lightness vectors and HWB red with slash alpha are checked. Tests remain in gradient_test.go; no production code or additional test file.

Evidence status: tests committed on main but not executed. These CSS Color 4 parser paths are tracked separately from the SVG 2 baseline requirement set; independent renderer comparison and full test execution remain outstanding.


### L368 — Wide RGB/XYZ source-space endpoints and alpha (2026-12-16)

Added black/reference-white endpoint tests for ten supported CSS color() source spaces, including the distinct XYZ D50 and D65 white points. Added alpha preservation tests across representative Display-P3, A98 RGB, Rec.2020, ProPhoto RGB, and XYZ inputs. All cases remain in gradient_test.go; no production change or new test file.

Evidence status: tests committed on main but not executed. Independent reference-renderer/color-science comparison, gofmt, focused/full tests, and vet remain outstanding.


### L369 — gradient stop precision through sampling (2026-12-16)

Gradient stops now retain normalized float64 RGBA alongside the legacy NRGBA view. `stop-opacity` multiplication no longer rounds alpha to 8-bit at parse time; sRGB/linearRGB interpolation, solid endpoints, and radial repeat-boundary averaging return NRGBA64 so raster conversion is the quantization boundary. Tests cover fractional alpha and linear-light midpoint precision in gradient_test.go. RGB source parsing remains 8-bit and is explicitly not claimed as full-precision wide-gamut preservation. Tests have not been executed; formatting, focused/full Go tests, vet, and independent reference rendering remain pending.


### L370 — fractional CSS Color 4 color() gradient stops (2026-12-16)

Gradient `stop-color: color(...)` now has a float64 parsing path that avoids intermediate 8-bit channel quantization for sRGB, linear-sRGB, Display-P3, A98 RGB, Rec.2020, ProPhoto RGB, and XYZ variants. Existing conversion/gamut mapping is reused; stop-opacity is applied once to the unassociated alpha channel. Regression tests cover fractional sRGB channels, alpha multiplication, and fractional Display-P3 conversion in gradient_test.go. The legacy NRGBA compatibility view is still quantized, and Lab-family/HWB/legacy rgb/hsl stop syntaxes are not yet upgraded. Tests remain unexecuted; formatting, focused/full tests, vet, and independent renderer comparison are pending.


### L371 — Lab/LCH/OKLab/OKLCH gradient stop precision (2026-12-16)

Lab-family conversion now has a float64 result path, preserving fractional converted sRGB channels and alpha for gradient stops without first passing through 8-bit NRGBA. The existing color parser uses the same conversion helper and retains its compatibility output. Added table-driven Lab, LCH, OKLab, and OKLCH gradient regressions in gradient_test.go. HWB and RGB/HSL functional color precision, as well as inherited/currentColor precise-value propagation, remain uncovered. No local test execution or reference-browser validation has yet occurred.


### L372–L373 — RGB/HSL/HWB and inherited functional stop precision (2026-12-16)

RGB(A), HSL(A), and HWB gradient stops now have float64 conversion paths, including modern slash-alpha and legacy comma-separated RGB(A) syntax. HSL and HWB conversion avoid 8-bit intermediate values. Explicit `stop-color: inherit` preserves a parent's fractional functional color channels. Regression cases are consolidated in gradient_test.go. `currentColor`, CSS variable substitution, and complete computed-style precision propagation remain follow-up work; no local Go tests or independent browser comparisons have run.


### L374 — currentColor and CSS custom-property precision (2026-12-16)

Added float-preserving `currentColor` resolution from inherited `color` declarations and gradient-local `var()` substitution. Custom properties are searched through the ancestor chain; nested references, fallback arguments, missing references, and recursion limits are supported. Tests are grouped in gradient_test.go. Remaining work includes integrating precision into the shared computed-style/cascade pipeline, stylesheet rules, CSS-wide invalid-at-computed-value behavior across all paint properties, and gradient href edge cases. No Go test or browser-reference run was performed.


### L375–L376 — CSS custom-property identity and stop-color inheritance (2026-12-16)

Gradient `var()` lookup now preserves custom-property case sensitivity. A cyclic custom-property value can use the fallback at the consuming `var()` expression. Gradient stop-color now inherits when omitted or set to `unset`; `initial` remains opaque black. Regressions remain consolidated in gradient_test.go. Remaining work includes stylesheet selectors/cascade, full shared computed-style integration, escaped custom-property identifiers, CSS-wide revert semantics, and reference-browser validation. No local Go tests or gofmt were run.


### L377 — ancestor custom-property and currentColor regression baseline (2026-12-16)

The existing inline/presentation-attribute path now has grouped regression source in `gradient_test.go` for root and intermediate-ancestor custom-property inheritance, nearest-declaration precedence, stop-local overrides, and inherited root `currentColor` with fractional RGBA channels. This does not establish stylesheet cascade support. Tests remain unexecuted; gofmt, focused/full Go tests, vet, and independent renderer comparison are outstanding.

Next protocol increment: integrate bounded `<style>` stylesheet rules into shared computed-style resolution, starting with type/class/ID selectors, specificity, source order, and `!important`. Keep gradient tests in `gradient_test.go`.


### L378 — initial SVG stylesheet cascade (2026-12-16)

Implemented an initial bounded stylesheet path in the shared style lookup:
- retain character data from SVG `style` elements, with a 1 MiB per-element bound;
- collect style rules in document order;
- match compound type, universal, class, ID, and combined type/class/ID selectors;
- select declarations by importance, specificity, then source order;
- apply stylesheet declarations above presentation attributes and below ordinary inline declarations, while honoring stylesheet `!important` over inline normal declarations;
- route `styleFor` property lookup through the shared cascade path.

Grouped regressions were added to existing `color_test.go` for selector specificity, inline precedence, source order, and `!important`. No new test file was added.

Known exclusions: descendant/child/sibling combinators, attribute selectors, pseudo-classes, escaped identifiers, at-rules, media queries, external stylesheets, and full CSS tokenization are not implemented. The current parser is a deliberately limited static subset, not full CSS conformance. Tests are authored but not executed; gofmt, focused/full Go tests, vet, and browser comparison remain outstanding.


### L379 — CSS combinator and attribute selector subset (2026-12-16)

Extended the bounded selector matcher in `engine.go`:
- descendant combinator (whitespace);
- child combinator (`>`);
- attribute presence and exact-value selectors;
- attribute token (`~=`), language-prefix (`|=`), prefix (`^=`), suffix (`$=`), and substring (`*=`) matching;
- specificity accounting for attribute selectors;
- quoted attribute values.

Grouped regressions were added to the existing `color_test.go` for nested descendant/child matching and representative attribute matching. No test file was added.

Known limitations remain: adjacent/general sibling combinators, pseudo-classes/elements, namespace-qualified selectors, CSS escapes, case-sensitivity flags, and standards-complete tokenization. This is a bounded static subset only. Tests have not been executed; gofmt, focused/full tests, vet, and browser comparisons remain outstanding.


### L380 — stylesheet custom properties in gradient var() resolution (2026-12-16)

Gradient custom-property lookup now consults the stylesheet cascade on each node in the ancestor walk, while preserving case-sensitive custom-property names. Inline custom-property declarations retain precedence over stylesheet normal declarations; stylesheet `!important` declarations beat inline normal declarations. Existing recursive `var()` expansion therefore sees stylesheet-defined values and inherited ancestor values instead of only XML attributes and inline style declarations.

Added one grouped regression to the existing `gradient_test.go` for a class-selected ancestor custom property, inherited lookup from a gradient descendant, fractional CSS Color 4 payload preservation, and custom-property case sensitivity. No new test file was added.

Evidence remains source-only: no gofmt, Go test, vet, or independent browser comparison has been run in this environment.


### L381 — sibling combinators and structural pseudo-classes (2026-12-16)

Expanded the bounded stylesheet selector matcher:
- adjacent sibling combinator (`+`);
- general sibling combinator (`~`);
- structural pseudo-classes `:root`, `:first-child`, `:last-child`, and `:only-child`;
- sibling matching follows the parsed element-child order;
- pseudo-classes contribute class-level specificity.

Added grouped regressions to the existing `color_test.go` for adjacent/general sibling matching and structural pseudo-classes. Also corrected escaped raw-string delimiters in the previously added selector test fixtures. No test file was added.

Remaining exclusions include functional pseudo-classes (including `:nth-child()`), pseudo-elements, namespace selectors, CSS escapes, attribute case flags, at-rules/media queries, and complete CSS tokenization. Tests are committed but not executed; formatting and Go validation remain outstanding.


### L382 — functional nth structural pseudo-classes (2026-12-16)

Added support for `:nth-child()`, `:nth-last-child()`, `:nth-of-type()`, and `:nth-last-of-type()` using integer, odd/even, and `an+b` formulas, including negative coefficients and whitespace normalization. The formula parser rejects malformed expressions and matching uses element-child order; of-type variants count only siblings with the same element name. Selector tokenization preserves whitespace inside functional pseudo-class arguments, including spaced `an+b` expressions. Pseudo-class specificity is counted at the class level.

Grouped regression coverage was added to the existing `color_test.go`, including mixed element siblings and formula parsing edge cases. No test file was added.

The `of S` clause in Selectors Level 4 nth syntax, nested functional selector lists, pseudo-elements, namespace selectors, CSS escapes, and full tokenization remain unsupported. Source and tests are committed; runtime test execution and formatting remain outstanding.


### L383 — functional and type structural pseudo-classes (2026-12-16)

Added :not(), :is(), and :where() selector-list matching. Specificity follows the functional pseudo-class rules: :not() and :is() use the maximum argument specificity, while :where() contributes zero. Selector-list splitting respects commas nested inside functional arguments and quoted strings. Added :empty, :first-of-type, and :last-of-type. Added grouped tests to the existing color_test.go for matching and specificity. Runtime validation remains outstanding.


### L384 — Selectors Level 4 nth-child `of S` filters (2026-12-16)

Added filtered sibling indexing for `:nth-child(An+B of S)` and `:nth-last-child(An+B of S)`. The filter accepts selector lists and evaluates matching element siblings before calculating the forward or reverse position. Specificity includes the nth pseudo-class plus the maximum specificity of the filter selector list. The `of S` clause is rejected for `nth-of-type` variants. Added grouped regressions to `color_test.go` for class, ID, attribute and selector-list filters, reverse indexing, specificity, and invalid syntax. Runtime validation remains outstanding.


L384 follow-up: implemented the CSS attribute selector matcher used by presence and value selectors, covering `=`, `~=`, `|=`, `^=`, `$=`, and `*=` operators. Added grouped operator regressions to `color_test.go`. Also covered tabs/newlines around the nth `of` keyword. Runtime validation remains outstanding.


### L385 — attribute selector case flags and selector syntax validation (2026-12-16)

Added CSS attribute selector `i` and `s` flags. The `i` flag applies ASCII case-insensitive matching; `s` explicitly preserves case-sensitive matching, which is also the default. Attribute parsing now validates unsupported flags and duplicate flag tokens. Hardened selector combinator parsing to reject leading, trailing, and repeated combinators while preserving valid descendant, child, adjacent-sibling, and general-sibling forms. Added grouped regressions in the existing `color_test.go`. Runtime validation remains outstanding.


### L386 — CSS escaped selector identifiers (2026-12-16)

Added CSS identifier escape consumption and decoding for simple escapes and one-to-six-digit hexadecimal escapes, including the optional whitespace terminator. Escaped identifiers are decoded before matching ID, class, and element type selectors; the selector scanner preserves escaped whitespace and escaped combinator characters as part of the identifier. Added grouped regression coverage in `color_test.go` for punctuation, whitespace, hexadecimal Unicode escapes, type names, and escaped-selector specificity. CSS string escapes inside attribute values and complete CSS tokenization remain future work. Runtime validation remains outstanding.


### L387 — CSS attribute selector escapes (2026-12-16)

Extended CSS escape handling to attribute selectors. Attribute names and unquoted identifier values now decode simple and hexadecimal escapes; quoted values decode CSS string escapes, including escaped quotes, hexadecimal escapes, and escaped newline continuations. Attribute-selector scanning now respects escaped closing brackets and quoted delimiters. Added grouped tests in `color_test.go` for escaped attribute names/values and string continuation. Full CSS tokenizer behavior and namespace-qualified attributes remain outstanding. Runtime validation remains outstanding.


L387 follow-up: attribute identifier tokens are now validated as single CSS identifiers, so unescaped whitespace in attribute names or unquoted values is rejected rather than being accepted as a literal name/value. Added malformed-token regression cases in `color_test.go`.


### L388 — CSS language-range pseudo-class

The bounded stylesheet selector subset now recognizes :lang() using inherited xml:lang / lang, nearest-declaration override, empty-value inheritance reset, case-insensitive language-prefix matching, selector lists, and wildcard ranges. Added grouped regressions to color_test.go; no new test file was added.

Evidence is source-only until Go tests, gofmt, vet, and independent browser comparison are executed.

### L389 — selector tokenizer robustness

Hardened selector-list and functional-argument scanning for escaped delimiters, quoted strings, nested functions, and bounded nesting depth. Added grouped regressions to color_test.go without adding test files. Runtime validation remains outstanding.

### L390 — CSS namespace selectors

Added namespace-aware type and attribute selector resolution from @namespace declarations, including prefix, default, wildcard, and empty-namespace forms. Element namespace URIs are retained separately from local names; unqualified attribute matching remains namespace-free. Grouped regressions added to color_test.go.

### L391 — stylesheet block scanner

Rule block boundaries now account for nested braces, quoted strings, and escapes. Unsupported block at-rules are skipped as complete blocks, avoiding accidental parsing of nested declarations as top-level rules. Tests remain grouped in color_test.go.

Implementation/test source is committed; runtime validation is pending.

### L392 — CSS at-rule handling

Stylesheet parser now skips @import/@charset statements before namespace declarations and safely skips unsupported statement/block at-rules as complete units. Added regression coverage ensuring subsequent ordinary rules are still parsed and conditional nested declarations are not applied. Tests remain in color_test.go.

Runtime validation remains pending.

### L393 — declaration parser boundaries

Regression coverage now exercises quoted and nested semicolon/colon values, escaped property identifiers, custom-property strings containing priority-like text, and malformed delimiters followed by valid declarations. Unmatched closing delimiters invalidate the current declaration rather than silently resetting the scanner.

### L394 — directionality pseudo-class

The stylesheet matcher now supports :dir(ltr) and :dir(rtl) from explicit inherited dir attributes. It deliberately does not infer auto direction from text. Grouped regressions cover inherited and overridden values plus invalid forms.

### L395 — functional pseudo-class list semantics

The matcher now validates :is()/:where() using forgiving selector-list semantics and :not()/nth-child(... of ...) using strict semantics. :where() argument specificity is zero while argument validity is still checked. Grouped regression cases remain in color_test.go.

Runtime validation remains pending.

### L396 — attribute selector coverage

Attribute selector matching now handles empty quoted values, explicit case flags, and namespace wildcard candidates including wildcard local names. Wildcard namespace lookup checks every matching attribute, avoiding map iteration nondeterminism. Regressions remain grouped in color_test.go.

Runtime validation remains pending.

### L397 — structural selector parsing

Improved An+B formula token validation and `nth-child(... of ...)` clause scanning. Regression coverage includes malformed whitespace, filtered sibling lists, reverse positions, and foreign namespace type positions. Tests remain grouped in color_test.go.

Runtime validation remains pending.

### L398 — namespace selector boundaries

Namespace-qualified universal type selectors and escaped pipe/local-name handling are now covered. Escaped pipes are no longer treated as namespace separators during selector preprocessing. Regressions remain in color_test.go.

Runtime validation remains pending.

### L399 — nested CSS namespace coverage

Default namespace transformation now traverses selector-list functional pseudo-class arguments and nth-child filters while preserving non-type selectors. Added escaped namespace identifier and malformed escape regressions in color_test.go.

Runtime validation remains pending.

L399 follow-up: selector-list namespace expansion now discards invalid forgiving-list members but rejects invalid strict `:not()` members.

### L400 — CSS namespace declaration parsing

Namespace declarations now use token-aware parsing for quoted and `url(...)` URI values, decode escaped prefixes, enforce reserved prefixes, and isolate malformed declarations from subsequent valid rules. Regression tests remain in color_test.go.

Runtime validation remains pending.

### L401 — namespace scope

Covered escaped whitespace in unquoted namespace URLs, per-style-element namespace isolation, late namespace declaration ordering, and empty default namespace reset. Regressions remain in color_test.go.

Runtime validation remains pending.

### L402 — wildcard namespace selector matching

Universal namespace type matching now preserves remaining compound constraints. Universal namespace attribute selectors evaluate the requested attribute value/operator against candidates instead of matching on attribute presence alone. Tests remain grouped in color_test.go.

Runtime validation remains pending.
### L403 — XML expanded-name CSS selector integration (2026-12-16)

Added grouped stylesheet-level coverage for exact SVG namespace selectors, wildcard element namespaces, the reserved XML namespace through both `xml` and an alias prefix, namespaced `xml:lang` / `xml:space` attributes, empty-namespace element and attribute selectors, and the distinction between unqualified `lang` and `xml:lang`. A public raster-pixel assertion checks that the matched declaration affects rendered output. Tests are in `color_test.go`; no per-case test file was added.

Evidence status: authored/committed, not executed. Full Go tests, vet, formatting, and independent browser comparison remain pending. This row is targeted namespace-selector evidence, not complete XML or CSS conformance.

Next: L404 covers namespace-aware selectors nested in functional pseudo-classes and filtered structural selector lists, retaining forgiving versus strict selector-list semantics.

### L404 — Nested CSS namespace selector lists (2026-12-16)

Namespace resolution now descends into `:is()`, `:where()`, `:not()`, and `:nth-child(... of ...)` selector arguments. Invalid namespace members are discarded only for forgiving `:is()` / `:where()` lists; strict `:not()` and filtered structural selector lists reject unresolved members. An explicit empty namespace prefix (`|name`) selects no-namespace elements without requiring a default `@namespace` declaration. Regression cases are grouped in `color_test.go`.

Evidence status: source and tests authored/committed, not executed. Full Go tests, vet, formatting, and independent renderer comparison remain pending.

### L405 — XML language inheritance and CSS `:lang()` (2026-12-16)

Added end-to-end coverage for inherited `xml:lang` and unqualified `lang` across SVG and foreign-namespace ancestors/descendants, same-element `xml:lang` precedence, empty `xml:lang` inheritance stops, namespace-qualified `[xml|lang]`, and language subtag boundary matching (`en` must not match `eng`). Cases are grouped in `color_test.go`; parser retention of per-element expanded-name XML attributes is already grouped in `xml_test.go`.

Evidence status: regression test authored and committed, not executed. Formatting, Go tests, vet, and independent browser comparison remain pending. Next: L406 audits effective inherited `xml:space` behavior and rendering whitespace.

### L406 — `xml:space` support boundary (2026-12-16)

Parser-level retention of per-element `xml:space` values (`preserve` / `default`) is covered in the existing `xml_test.go`. The rendering engine does not currently consume this attribute, and SVG `text` / `tspan` layout is not implemented. Effective whitespace-preservation behavior is therefore unsupported, not complete. The text layout plan now explicitly requires `xml:space` inheritance semantics in its compatibility contract before text rendering is enabled.

Evidence status: source audit and documentation only; no production behavior change or runtime validation. Do not count this as SVG text / whitespace conformance.

### L407 — SVG 1.1 Paths and Basic Shapes clause inventory seed (2026-12-16)

Added a bounded normative inventory aligned to SVG 1.1 Second Edition Chapters 8 and 9, with SVG 2 Geometry Properties tracked separately. The first rows map path command families, `rect`, `circle`, `ellipse`, `line`, `polyline`, and `polygon` to `engine.go` and the existing grouped `path_parser_test.go` / `geometry_bounds_test.go` evidence. Each row records a partial status and concrete normative gaps; no chapter-wide conformance claim or percentage is made.

Audit finding: `parseFloatPoints` currently tokenizes on whitespace/commas and silently drops malformed or non-finite coordinate pairs. This behavior needs comparison with the normative points grammar and error handling before it can be classified as accepted. `rect` rounded-corner coupling (`rx` / `ry`) was subsequently confirmed implemented; see the L407 source-audit refinement below.

L407 source-audit refinement: `renderNodeContent` already implements the lone-`rx` / lone-`ry` coupling and rejects negative corner radii, so these are not current implementation gaps. Remaining rounded-rectangle audit items are clamping radii to half the corresponding dimensions, percentage lengths, and agreement between rendered corners and analytical geometry bounds. `parseFloatPoints` silently drops malformed/non-finite coordinate pairs; normative error handling remains unresolved and no behavior change is made pending clause-level verification.


### L408 — Coordinate systems and viewport mapping inventory (2026-12-16)

Added an SVG 1.1 §7 inventory for viewBox parsing, preserveAspectRatio syntax and mapping, root/nested viewport setup, and transform-list composition. Existing implementation traces and grouped evidence are recorded with explicit partial/unverified gaps. `viewbox_parser_test.go` now includes all nine alignment positions for both `meet` and `slice`, and checks that `none` uses non-uniform scaling regardless of optional meet/slice tokens. Tests remain unexecuted in this environment; do not treat this as a verified pass.



### L409 — Length-unit source audit (2026-12-16)

The existing `number()` helper already resolves absolute SVG/CSS units at 96 CSS px per inch; `nestedSVGLength` delegates to it. Added grouped tests in `engine_viewport_test.go` for px/in/cm/mm/Q/pt/pc conversions, percentage reference resolution, rejection/fallback for unsupported or non-finite units, and nested SVG viewport origin/size integration. The L408 gap statement is refined: absolute units are implemented; context-dependent CSS units and transformed viewport integration remain unverified.

SVG 2 removes legacy `defer` from `preserveAspectRatio` (per the SVG 2 Changes document). The current parser continues to accept it as a legacy compatibility extension; strict SVG 2 grammar conformance is therefore not claimed.



### L410 — Transformed nested viewport clipping (2026-12-16)

Added an integration regression in `engine_viewport_test.go` contrasting transformed nested SVG clipping with `overflow="visible"`. The clipping implementation inverse-maps destination pixel centers through the affine transform and tests them against the viewport rectangle. The missing-context fallback `nestedSVGParentViewportSize` still uses separate column magnitudes and is not proven for rotated/skewed containing blocks. Status remains Partial pending execution and broader nested/use/filter integration coverage.



### L411 — `<use>` coordinate reference checks (2026-12-16)

Added one grouped render-level test in `engine_viewport_test.go` to verify `<use x="50%" y="50%">` against the active 100×80 root viewport and verify `x="1in"` plus a local translate transform. The implementation already routes use coordinates through `nestedSVGLength`; no production change was justified by this audit. The missing-context affine fallback and symbol/nested viewport integration remain Partial / unverified.



### L412 — `<use>` symbol viewport dimensions and viewBox

Added `TestUseSymbolViewportDimensionsAndViewBoxAlignment` to the existing viewport test module. It covers absolute and percentage use-level viewport dimensions for a referenced symbol, and checks the expected meet-aligned painted region plus transparent exterior pixels. This test is unexecuted and does not establish full symbol conformance. Symbol dimension fallback/invalid overrides and nested instance chains remain open.



### L413 — Nested use context restoration and dimension validation

Added `TestNestedUseSymbolViewportContextRestores` to verify an inner `<use>` uses its enclosing symbol's viewBox coordinate dimensions and that the following sibling `<use>` returns to the root viewport. Added `TestUseViewportDimensionOverrideValidation` for zero, positive, percentage, absolute-unit, negative, malformed, and non-finite override values. These regressions are unexecuted. Current implementation accepts zero as a non-negative override but produces no painted viewport for zero extent; invalid/negative values fall back to the referenced symbol dimensions. Normative default/intrinsic dimension behavior remains open.



### L414 — Affine containing-viewport fallback audit (2026-12-16)

Next bounded slice: correct the missing-context `nestedSVGParentViewportSize` estimate for non-singular affine transforms. The current independent column-length division does not account for the cross-axis contribution of skew. The planned implementation solves the two transformed bounding-extent equations using absolute matrix coefficients and keeps the existing scale-based estimate only when the system is singular, near-singular, or yields invalid dimensions. Grouped unit tests belong in the existing `engine_viewport_test.go`; no new test file is planned.

Evidence status before implementation: source audit only. This is a targeted coordinate-system fallback improvement, not complete transformed viewport or SVG conformance. Runtime Go tests, vet, formatting, and independent renderer comparison remain pending.


L414 implementation evidence (2026-12-16): the no-context affine fallback now solves the transformed width/height extent system for non-singular transforms, rather than treating the two matrix column lengths as independent axes. This corrects skew cross-axis contribution when the recovered dimensions are finite and positive. A deterministic legacy fallback remains for singular or invalid systems. Grouped tests were added to `engine_viewport_test.go` (skew, combined skew/non-uniform scale, reflection, singular fallback); test-file count is unchanged. Runtime validation is pending, so status remains Partial / unverified.


### L415 — Nested SVG default viewport dimensions and clipping (2026-12-16)

Audit target: the nested SVG render wrapper must use the same resolved viewport width/height as the nested viewport matrix. A `viewBox` establishes user coordinate dimensions and must not replace the CSS-pixel viewport dimensions when nested `width` / `height` are omitted. Also verify that nested SVG elements still establish a viewport and apply the default clipping behavior when both dimensions and viewBox are omitted. Regressions will be grouped in `engine_viewport_test.go`; no additional test file is planned. This work is scoped to nested viewport semantics and does not claim root-document intrinsic sizing conformance.


L415 implementation evidence (2026-12-16): the nested SVG wrapper previously substituted viewBox width/height for omitted nested viewport dimensions when computing its clip rectangle, while the actual viewport mapping used the containing viewport. It also skipped clipping when dimensions and viewBox were all omitted. The wrapper now uses the resolved nested viewport dimensions consistently and clips default nested viewports unless overflow is visible. Added two render-level regressions in `engine_viewport_test.go`; test-file count unchanged. Status remains Partial pending execution and external conformance comparison.


### L416 — Root SVG viewport sizing audit

Next slice separates the output raster dimensions from the root SVG viewport and the root viewBox user coordinate system. Audit root `width` / `height` handling for absent values, physical units, and percentages against the Render API's actual containing-viewport contract before changing behavior. Keep scalar length cases in the existing `length_units_test.go` and integration cases in `engine_viewport_test.go`; do not create a new test file. Percentage sizing remains an explicit open question until the containing viewport semantics are grounded.


### L416 — Root SVG intrinsic dimensions and output sizing (2026-12-16)

Implemented a bounded correction to omitted output-dimension inference in `Render`: a complete pair of positive absolute root `width` / `height` lengths now supplies the intrinsic ratio, including CSS absolute units; otherwise a usable root `viewBox` supplies the ratio. Context-dependent percentage lengths are not parsed as absolute dimensions because `Render` does not receive an external containing viewport. With no viewBox, the existing output-dimension fallbacks remain. Grouped public API tests were added to the existing `svg2image_test.go`; test-file count unchanged. This separates output raster sizing from viewBox user-coordinate mapping but does not claim full SVG intrinsic-sizing conformance for embedding, CSS sizing, or percentage viewport resolution. Tests remain unexecuted and status remains Partial / unverified.


### L417 — Root SVG zero, negative, and percentage dimensions

Next audit: distinguish root viewport dimensions from the L416 intrinsic aspect-ratio calculation. Verify SVG behavior for explicit zero and negative root width/height, omitted values, and percentage lengths when no external containing block is available. Trace both public `Render` output-size inference and `renderTreeWithBudget` mapping so they cannot disagree. No implementation claim is made yet; expected behavior must be established before adding regression tests. Existing `svg2image_test.go` and `length_units_test.go` are the intended test locations; no new test file.


L417 implementation evidence (2026-12-16): root zero dimensions now disable painting even when a viewBox is present; zero percentage values are recognized as zero. Negative dimensions are invalid and fall back instead of becoming negative root user-space dimensions. A shared root intrinsic-size resolver is used by both `Render` output-dimension inference and `renderTreeWithBudget` when no viewBox exists. Added grouped render-level regressions in `svg2image_test.go`; test-file count unchanged. The W3C SVG 2 coordinate-system rules state that zero viewport dimensions disable rendering; the SVG 2 intrinsic-sizing rules exclude percentage values from intrinsic width/height and use the absolute width/height pair before viewBox when deriving intrinsic aspect ratio. CSS cascade integration remains open for L418. Status Partial / unverified pending execution.


### L418 — Root SVG CSS sizing cascade

Audit target: root `width` and `height` are presentation attributes and may be overridden by CSS sizing properties. Check stylesheet and inline style precedence against the existing CSS cascade implementation, then make output-size inference and render suppression consume the same resolved values. Grouped tests belong in `svg2image_test.go`; no new test file planned.


L418 implementation evidence (2026-12-16): root width and height now resolve through the existing CSS cascade function rather than reading only raw XML attributes. This allows stylesheet and inline CSS dimensions to override presentation attributes for intrinsic aspect ratio and zero-size suppression. Invalid negative numeric CSS declarations fall back to the presentation attribute. Added grouped public API regressions in `svg2image_test.go` for inline style, stylesheet, negative style fallback, and zero CSS width. Test-file count unchanged. Runtime validation remains pending; status Partial / unverified.


### L419 — Root percentage sizing contract

Audit target: establish the difference between the SVG intrinsic-sizing algorithm used for embedded content and this library's standalone byte-to-raster API. Percentage width/height must not be assigned a fabricated containing block. Keep the existing `viewBox` intrinsic ratio fallback where appropriate, and document any host-layout behavior the API cannot represent. Tests remain grouped in existing sizing test modules.


L419 implementation evidence (2026-12-16): documented `Options.Width` / `Height` as output raster pixel dimensions, not an external CSS containing block. Root percentage dimensions are excluded from intrinsic width/height calculations; when one output dimension is inferred, a valid `viewBox` supplies the intrinsic ratio unless both root dimensions are absolute lengths. With both output dimensions explicit, the caller's raster surface is authoritative. For no-viewBox standalone rendering, percentage and `auto` root dimensions retain the deterministic output-surface fallback; this does not claim host-document CSS layout or external containing-block percentage resolution. Added grouped public API tests in the existing `svg2image_test.go` for percentage ratio fallback, explicit raster surface, and auto fallback. No new test file. Runtime verification remains pending; status Partial / unverified.


### L420 — Root SVG intrinsic dimension edge matrix

Next audit: consolidate absolute, percentage, auto, omitted, zero, negative, malformed, and unsupported root width/height values into a single table-driven matrix. Verify CSS cascade precedence and ensure malformed values cannot be interpreted as absolute intrinsic dimensions. Tests remain grouped in `svg2image_test.go`; no new test file.


L420 implementation evidence (2026-12-16): added a table-driven edge matrix to the existing `svg2image_test.go` for absolute pairs, mixed absolute/percentage values, percentage pairs, `auto`, omitted values, malformed strings, unsupported relative units, and no-viewBox absolute dimensions. The matrix verifies that only a complete absolute width/height pair takes precedence over a valid viewBox ratio. No production change was needed for this slice; standalone percentage/auto behavior is documented in L419. Test-file count unchanged. Runtime validation remains pending; status Partial / unverified.


### L421 — Root sizing cascade edge cases

Audit target: exercise the existing shared CSS style resolver for `!important`, specificity, source order, inline styles, and invalid declarations on the outermost SVG width/height properties. Ensure intrinsic sizing and zero-viewport suppression use the same winning declaration. Tests remain grouped in `svg2image_test.go`.


L421 implementation evidence (2026-12-16): added public API tests in the existing `svg2image_test.go` covering stylesheet `!important`, inline normal declarations, ID-vs-class specificity, equal-specificity source order, and stylesheet override of a zero presentation attribute. The existing CSS cascade resolver is reused by both root intrinsic sizing and root zero-size suppression; no production changes were required. Test-file count unchanged. Runtime validation remains pending; status Partial / unverified.


### L422 — Root viewBox and computed viewport interaction

Next audit: separate root intrinsic sizing from the actual viewBox-to-output viewport transform. Verify meet/slice/none behavior on non-square surfaces, and distinguish zero viewBox extents from zero root viewport dimensions and malformed viewBox syntax. Tests remain in existing viewport modules.


L422 implementation evidence (2026-12-16): added viewport integration coverage to the existing `engine_viewport_test.go` proving root `viewBox` mapping for `meet`, `slice`, and `none` on a non-square raster surface. The tests distinguish zero viewBox extents (valid but non-rendering), malformed syntax (reported error), and negative extents (invalid viewBox treated as absent, with root dimension fallback). The output surface remains independent from the root viewBox user-coordinate dimensions. No production code change was required in this slice. Test-file count unchanged. Runtime validation remains pending; status Partial / unverified.


### L423 — Root viewBox and CSS preserveAspectRatio cascade

Next audit: verify whether root `preserveAspectRatio` uses the shared CSS cascade or the raw XML attribute, then cover default, presentation attribute, stylesheet, inline style, and invalid computed values. Keep tests in `engine_viewport_test.go`.


L423 implementation evidence (2026-12-16): root and nested SVG viewport transforms now obtain `preserveAspectRatio` through the shared CSS cascade resolver. Added grouped root tests for presentation-attribute alignment, stylesheet override, inline-style override, and `defer` prefix handling. The implementation reuses existing cascade logic and adds no test file. Runtime validation remains pending; status Partial / unverified.


### L424 — preserveAspectRatio invalid values and nested SVG cascade

Next audit: test invalid computed values and nested SVG stylesheet/inline overrides after the L423 cascade integration. Keep all cases in `engine_viewport_test.go` and retain deterministic error/fallback semantics.


L424 implementation evidence (2026-12-16): added parser boundary coverage for valid defaults, alignment values, `meet`/`slice`, `none`, and `defer`, alongside invalid alignment/mode and extra-token errors. Added nested SVG render tests for stylesheet and inline-style cascade, plus public API checks for invalid effective root values. The L423 production resolver already covered nested SVG; no additional production change or test file was needed. Invalid effective values currently surface as render errors. Runtime validation remains pending; status Partial / unverified.


### L425 — preserveAspectRatio cascade precedence and nested initial behavior

Next audit: cover `!important`, specificity, source order, omitted nested values, and sibling isolation for root/nested viewport mappings. Keep tests grouped in `engine_viewport_test.go`.


L425 implementation evidence (2026-12-16): added root viewport tests for `!important`, ID-versus-class specificity, and equal-specificity source order. Added nested viewport coverage proving omitted `preserveAspectRatio` uses centered `meet` and sibling mappings remain isolated. No production change or test file addition was required. Runtime validation remains pending; status Partial / unverified.


### L426 — root/nested viewport style semantics audit

Next audit: determine and test the supported CSS-wide keyword behavior (`inherit`, `initial`, `unset`, `revert`) for `preserveAspectRatio`, including empty declarations and presentation-attribute fallback. Keep tests in `engine_viewport_test.go`.


L426 implementation evidence (2026-12-16): root and nested viewport mapping now resolve CSS-wide keywords through `computedPreserveAspectRatio`. Omitted/empty, `initial`, and `unset` use centered `meet`; explicit `inherit` follows the parent computed value. Added tests for presentation-attribute override, empty declaration fallback, and nested explicit inherit/unset. `revert` is currently approximated as the initial value because cascade origins/layers are not modeled. No test-file addition. Runtime validation remains pending; status Partial / unverified.

### L427 — nested viewport CSS inheritance and invalid-value audit

Next: verify inheritance through intermediate elements, invalid child values, stylesheet/inline keyword parsing, root keyword behavior without a presentation attribute, and sibling isolation. Preserve the documented `revert` limitation until cascade-origin support exists.


L427 implementation evidence (2026-12-16): stylesheet-based nested `inherit` now has regression coverage through an intermediate group with no declaration; stylesheet `initial` and `unset` use the initial centered mapping; invalid nested values are rejected; root `inherit` without a parent uses the initial value. No production code or test file addition was required. Runtime validation remains pending; status Partial / unverified.

### L428 — viewport computed-value and CSS parser audit

Next: audit case handling, duplicate declarations, `!important` retention, inheritance through styled intermediate ancestors, and per-sibling computed-value isolation. Keep tests consolidated in `engine_viewport_test.go`. The current `revert` approximation remains a known limitation.

## Viewport CSS cascade follow-up (L428)

The consolidated `engine_viewport_test.go` suite now includes regression fixtures for case-insensitive CSS property names, duplicate inline and stylesheet declarations, mixed-case `!important`, preservation of important priority against later normal declarations, and later important declaration precedence. A nested viewport explicitly inheriting from a styled intermediate group is checked alongside an undeclared sibling to guard computed-value isolation. These are authored source-level regressions only until local Go execution and pixel/reference validation are available. The current `revert` behavior remains an author-only approximation, not full cascade-origin support.

L428 CSS identifier integration follow-up: the consolidated viewport cascade regression table now covers uppercase property names in both inline and stylesheet declarations and a hexadecimal CSS escape in the property identifier. This verifies the viewport property uses the shared ASCII-case-folding and CSS-escape decoding path. Runtime execution and independent-renderer validation remain pending.

L428 follow-up: CSS-wide keyword recognition for `preserveAspectRatio` now uses the shared CSS identifier escape decoder before matching. The consolidated viewport tests cover uppercase `INITIAL`, uppercase `UNSET`, and escaped `inherit`. Cascade-origin-aware `revert` and `revert-layer` remain explicit limitations. Runtime validation is pending.


L428 correction: CSS-wide keyword matching now applies ASCII case folding after CSS escape decoding; uppercase `INHERIT` is included in the consolidated regression table.

The escaped `inherit` regression uses a parent with a non-initial viewport alignment and checks rendered pixels, proving inheritance rather than merely accepting the token on a root element.

CSS-wide keyword coverage now includes stylesheet declarations as well as inline style: uppercase `INITIAL` must override a presentation attribute, and uppercase `INHERIT` must use a styled ancestor computed value. Tests remain source-level until executed.

CSS declaration priority recognizes escaped CSS identifiers for the trailing `!important` flag. The consolidated viewport cascade tests include `!impor\74 ant` followed by a later normal declaration and check that important priority is retained. Runtime validation is pending.
The viewport regression matrix also checks comment-separated escaped priority syntax and rejects a longer identifier near-match; runtime validation is pending.

Filter Effects secondary-input correction: `feBlend`, `feComposite`, and `feDisplacementMap` now use `SourceGraphic` when `in2` is omitted, including after `feFlood` or other input-independent primitives. The source-allocation preflight recognizes that implicit dependency. Consolidated `filter_test.go` cases compare omitted `in2` with explicit `SourceGraphic`; runtime validation remains pending.


### L480 — Nested marker viewport and affine placement

Added grouped public-render regressions in the existing `marker_test.go`:

- Nested marker paint extending beyond its containing marker's viewport must be clipped by the outer marker viewport.
- A `non-scaling-stroke` path under combined translation, rotation, and non-uniform scale must render identically to the equivalent path authored directly in world coordinates, including marker-end orientation and footprint.

No production change was justified by inspection. These cases are authored and committed but not runtime-verified; do not count them as passing until focused and full Go tests run. The test-file count is unchanged.


### L481 — Marker percentage reference coordinates with nontrivial viewBox

Added a consolidated render-level comparison in `marker_test.go`: a non-zero-origin, non-square marker viewBox with `xMidYMid meet` compares `refX="50%"` / `refY="25%"` against numeric viewBox-unit equivalents `refX="4"` / `refY="1"`. The full raster is compared, not only a helper return value. No production code changed. Runtime execution and independent-renderer validation remain pending; status Partial / unverified.


### L482 — Compound-subpath marker positions under affine transforms

Added a full-raster equivalence regression to the consolidated `marker_test.go`. One path contains two subpaths and applies `marker-start`, `marker-mid`, and `marker-end` simultaneously; the transformed version uses a composed affine matrix with non-uniform scale, shear, and translation, while the reference fixture uses equivalent world-space vertices. `auto-start-reverse` and `non-scaling-stroke` are included. No production change was made. Runtime and independent-renderer validation remain pending; status Partial / unverified.


### L483 — Compound and closed subpath marker endpoint semantics

Added three grouped render tests in `marker_test.go` for global `marker-start` / `marker-end` endpoints, `marker-mid` at interior vertices across open subpath boundaries, and global endpoint handling with multiple closed subpaths. The behavior is aligned with SVG 2 section 13.7.2: start/end refer to the complete path data, and mid applies to all other vertices. No production change. Runtime validation remains pending; status Partial / unverified.


### L484 — Closed-subpath marker overlap and paint order

Added two render-level cases in `marker_test.go` using distinct red/green/blue marker artwork to distinguish marker-start, marker-mid, and marker-end at a closed subpath. The fixtures assert the coincident endpoint paint order and that marker-mid appears only at interior vertices. Runtime results remain unverified; no production change.


### L485 — Marker orientation at starts and sharp joins

Added two asymmetric-marker raster equivalence tests to `marker_test.go`: `auto-start-reverse` versus explicit `180deg` at marker-start, and `auto` versus explicit `-45deg` at an east-to-north sharp join. Runtime execution and independent renderer comparison remain pending; no production change.


### L486 — Explicit angle units and closed-path seam orientation

Added grouped raster checks for explicit angle-unit equivalence (`deg`, `grad`, `rad`, `turn`) and auto orientation at a closed-subpath seam, using asymmetric marker artwork. Runtime and independent-renderer validation remain pending; no production change.


### L487 — Degenerate marker tangent fixtures

Added raster equivalence cases for auto orientation at a repeated vertex and on an all-zero-length path, both compared with explicit zero degrees. The 180-degree reversal expectation is deferred pending specification confirmation. Runtime validation remains pending; no production change.


### L488 — Reversal fallback and repeated zero-length vertices

Added regression tests for the SVG 2 exact-reversal rule (zero vector sum falls back to the incoming direction) and multiple repeated zero-length vertices. The current implementation already contains the incoming-direction fallback; no production change. Runtime validation remains pending. References: [SVG 2 Rendering Markers](https://www.w3.org/TR/SVG2/painting/#RenderingMarkers), [SVG 2 Path directionality](https://www.w3.org/TR/SVG2/paths.html#PathDirectionality).


### L489 — Open-subpath endpoint directionality

Added regression cases for leading/trailing zero-length segments at open-subpath endpoints and the positive-X direction fallback for an all-zero-length end vertex. Tests are in `marker_test.go`; production code unchanged. Runtime validation remains pending. References: [SVG 2 Path directionality](https://www.w3.org/TR/SVG/upcoming/paths.html#PathDirectionality), [SVG 2 Rendering Markers](https://www.w3.org/TR/SVG/latest/painting.html#RenderingMarkers).


### L515 — Marker viewport dimensions

Implemented source-level resolution for markerWidth/markerHeight defaults, malformed values, numeric values, percentages, and CSS absolute units. Zero disables marker painting; negative values return an SVG rendering error. Consolidated helper and render regressions are in `marker_test.go`. This remains Implemented — unverified: Go tests and independent-renderer comparisons have not run. Marker context-content style isolation and context-fill/context-stroke/currentColor ancestry remain open for L516.


### L516 — Marker content style isolation

Fixed marker content style inheritance so marker descendants resolve inherited properties from the marker's own document ancestry rather than the referencing shape. The referencing shape's fill/stroke paint is transferred only through explicit context-fill/context-stroke state, including the corresponding paint-server coordinate context. Added a consolidated currentColor isolation regression in `marker_test.go`. Status: Implemented — unverified; Go execution and independent-renderer comparison remain pending. More context paint variants and nested reference/resource cases are tracked in L517.


L516 follow-up: corrected marker-root `context-fill` resolution so the host context paint is injected before computing the marker element's own style. Added a rendered regression proving marker-root `fill="context-fill"` reaches child geometry. The case remains source-level/unverified.


### L521 inventory update — Marker context-stroke Pattern propagation

The consolidated `marker_test.go` now includes a two-level nested-`<use>` Marker fixture for host-specific Pattern `context-stroke` (red/blue sibling hosts). This complements the corresponding context-fill Pattern case. It is source-authored and unverified; no conformance percentage is inferred from the added fixture.


### L539 — Marker auto-start-reverse complex path geometry

The existing `marker_test.go` now includes render-level raster comparisons for a diagonal open path, a closed-path start seam with a computed tangent bisector, and a leading zero-length segment compared with its simplified equivalent. These extend the SVG 2 `auto-start-reverse` orientation matrix beyond axis-aligned open paths. Source-authored coverage only: Go execution and independent-renderer validation remain pending; no protocol coverage percentage is inferred.


### L540 — Bezier endpoint tangent orientation

Added grouped rendered-raster comparisons in `marker_test.go` for cubic and quadratic Bezier marker-start tangents under `auto-start-reverse`, including a cubic with a repeated initial control point. Each is compared against the equivalent explicit 270-degree orientation. Source-authored coverage only; no claim of runtime conformance until tests and independent-renderer comparisons run.


### L541 — elliptical-arc auto-start-reverse rendering

Added `TestMarkerAutoStartReverseArcEndpointTangents` to `marker_test.go`. It covers both sweep directions, a rotated elliptical arc, and a large-arc selection. For each path, the expected explicit angle is derived from the parsed analytic start tangent plus 180 degrees, and the full raster is compared with `orient="auto-start-reverse"`. Authored source coverage only; runtime and independent-renderer conformance remain unverified.


### L542 — arc marker-start/end/mid orientation semantics

Added `TestMarkerAutoStartReverseArcPositionSemantics` to the existing `marker_test.go`. The rendered tests check that the arc's analytic start tangent is reversed for `marker-start`, while `marker-end` and an intermediate `marker-mid` at an arc-to-arc join retain ordinary `auto` orientation. Full raster comparisons use asymmetric marker artwork. Source coverage only; runtime and independent-renderer validation remain pending.


### L543 — transformed path marker orientation

Added `TestMarkerAutoStartReverseTransformedPathGeometry` to `marker_test.go`. An oblique path is rendered under rotation, uniform/non-uniform scale, skewX, skewY, and nested transforms. Each complete raster is compared between `auto-start-reverse` and its explicit local reversed tangent angle. The asymmetric marker makes orientation differences observable. Source coverage only; runtime and independent renderer validation remain pending.


### L544 — non-scaling-stroke transformed marker tangent

Added `TestMarkerNonScalingStrokeAutoStartReverseUsesTransformedTangent` to the existing `marker_test.go`. The test applies a non-uniform scale to an oblique path with `vector-effect="non-scaling-stroke"`, then compares `auto-start-reverse` against the explicit reversed angle calculated from the transformed device-space tangent. It checks full raster equality with asymmetric marker artwork. Source coverage only; runtime and independent renderer validation remain pending.


### L545 — non-scaling marker skew and position semantics

Added `TestMarkerNonScalingStrokeAutoStartReverseAcrossSkewsAndPositions` to `marker_test.go`. It covers skewX and skewY on an oblique path under `vector-effect="non-scaling-stroke"`. For each transform, marker-start is compared with the explicit reversed transformed tangent; marker-mid and marker-end are compared with ordinary `auto` to ensure reversal is position-specific. Source coverage only; runtime and independent renderer validation remain pending.


### L546 — closed non-scaling marker seam

Added `TestMarkerNonScalingStrokeAutoStartReverseClosedPathSeam` to `marker_test.go`. The closed path is transformed by an affine matrix with both skew terms. The expected start angle is derived from the normalized incoming closing-segment vector and outgoing first-segment vector at the seam, transformed into device space, then reversed by 180 degrees. Mid and end positions are compared with ordinary `auto`. Source coverage only; runtime and independent renderer validation remain pending.


### L547 — zero-length closed-seam segments

Added `TestMarkerNonScalingStrokeClosedSeamSkipsZeroLengthSegments` to `marker_test.go`. It compares complete rasters for a baseline closed path and variants with a leading zero-length segment, trailing zero-length segment, repeated seam vertex, and both leading/trailing degeneracies. All cases use a nested affine transform and `vector-effect="non-scaling-stroke"`, checking that the start marker retains the same seam orientation and placement. Source coverage only; runtime and independent renderer validation remain pending.


### L548 — closed marker seam degeneracies with strokeWidth units

Added `TestMarkerStrokeWidthClosedSeamSkipsZeroLengthSegments` to the existing `marker_test.go`. It mirrors the L547 closed-subpath zero-length segment matrix using the default `markerUnits="strokeWidth"` behavior, an affine transform, and `orient="auto-start-reverse"`. Complete raster comparisons cover leading/trailing zero-length segments, an explicit repeated seam vertex, and combined degeneracies. Source-authored regression only: Go execution and independent-renderer comparison remain pending; no protocol coverage percentage is inferred.


### L549 — Marker overflow:auto viewport behavior (corrected in L550)

The initial L549 interpretation incorrectly clipped `overflow="auto"`. SVG 2 specifies that `auto` is visible when no scrolling mechanism is available; the default marker clipping comes from the separate UA stylesheet rule `marker { overflow: hidden; }`. The initial L549 behavior and test expectation were corrected in L550. See L550 for the final semantics and CSS cascade regression matrix.


### L550 — Marker overflow CSS cascade and CSS-wide keywords

Corrected L549's mistaken `auto` behavior against the SVG 2 snapshot: `auto` is visible in an SVG rendering environment without scroll UI, while the UA stylesheet separately defaults marker elements to `hidden`. Marker overflow now distinguishes the UA default from the CSS initial value and resolves `inherit`, `initial`, `unset`, and `revert`. Extended the existing L437 raster matrix with `auto` and `scroll`, and added end-to-end cascade tests for presentation attributes, stylesheet/inline precedence, `!important`, and CSS-wide keywords. Source regressions only; Go execution and independent-renderer comparison remain pending.


### L551 — Marker overflow invalid-value fallback

Marker overflow now distinguishes invalid SVG presentation attributes from invalid CSS declarations: invalid presentation attributes resolve to the CSS initial value (`auto`, visible in this SVG context), while invalid stylesheet/inline declarations are ignored so valid lower-priority declarations remain effective. Added four raster cases to the existing `marker_test.go`. This is a marker-focused fallback, not yet a general invalid-declaration cascade implementation. Source-authored regression only; Go execution and independent renderer comparison pending.


### L552 — Marker overflow invalid declaration filtering

Refined marker overflow resolution to filter invalid declaration values before cascade comparison, rather than merely rejecting the final winning stylesheet or inline value. This preserves lower-priority valid declarations when a higher-specificity or later stylesheet declaration is invalid. Added two raster cases to `marker_test.go`. CSS cascade layers and `revert-layer` are explicitly not implemented: the shared stylesheet parser currently skips at-rules, so this remains a separate CSS parser milestone. Source-authored tests only; runtime execution and independent renderer comparison pending.


### L553 — Basic CSS cascade layers

The stylesheet rule model now retains named top-level cascade-layer identity and first-declaration order. Marker overflow resolution observes normal and important layer precedence, including unlayered normal declarations. Added four raster cases to the existing `marker_test.go`. This is a deliberately limited first increment: nested/anonymous layers, conditional rules, imports, and `revert-layer` are not implemented yet. Go execution and independent renderer comparison pending.


### L554 — Marker overflow `revert-layer`

Marker overflow now recognizes `revert-layer` and re-runs its candidate cascade after rolling back the winning stylesheet layer. Inline style rollback is handled separately so author stylesheet declarations remain eligible. Four raster regressions cover normal, important, no-lower-layer, and inline cases. This does not yet constitute full CSS Cascade Level 5 support; nested/anonymous layers and important inline corner cases remain open. Go execution and independent renderer comparison pending.


### L555 — Layer identity across style elements

Added Marker overflow regressions for layer-order statements spanning multiple style elements, reopening a named layer, and distinct anonymous layer blocks. The layer registry is shared for a complete SVG stylesheet walk; named layers retain their established order and anonymous blocks receive unique identities. Nested layer tree ordering, conditional group rules, and `@import layer()` are not claimed as supported. Go execution pending.


### L556 — Hierarchical cascade layer ordering

Replaced the flat global layer index with a tree-aware ordering pass. Dotted layer names create missing ancestor identities; top-level and nested siblings retain first-declaration order; nested layers remain grouped under their parent even if discovered after a later top-level sibling. The parent's own implicit sublayer is ordered after nested children, yielding the expected normal/important reversal. Added three Marker raster regressions. Conditional grouping, escaped layer identifiers, `@import layer()`, and independent renderer verification remain unsupported/pending.


### L557 — Nested layer identity and implicit sublayers

Confirmed the L556 expectation: a parent's implicit sublayer follows nested child layers and therefore wins for normal declarations; important precedence is reversed. Added regressions for reopening a named child within one anonymous parent, isolating equal child names under distinct anonymous parents, dotted-name/block equivalence, and parent-versus-child normal/important ordering. No claim of complete CSS Cascade Level 5 support; Go execution pending.


### L558 — Nested and unlayered `revert-layer`

Fixed unlayered author `revert-layer`: it now removes declarations in the implicit outer author layer and reruns the cascade, allowing explicit layers and presentation hints to participate. Added four Marker raster regressions for nested normal/important rollback, explicit-layer fallback, and presentation-hint preservation. Inline-important special handling and full origin modeling remain incomplete; Go execution pending.


### L559 — Pattern href invalid-target and optional-reference semantics

Added a grouped render regression matrix in the existing `pattern_test.go` covering missing local fragment IDs, a local fragment that resolves to a non-Pattern element, external URI references, and a self-reference. Invalid template targets must not cause unrelated content to be inherited or painted. A complete local Pattern remains usable when its optional href is external or cyclic. No production change was made because the current resolver already follows these fallback semantics. Runtime test execution and independent-renderer validation remain pending; status Partial / unverified.


## Same-document fragment reference grammar update (L560, 2026-12-16)

The shared parseSVGLocalFragmentReference path used by Gradient href inheritance, Pattern href templating, and use now has a consolidated regression matrix for whitespace trimming, percent-decoding, literal-plus preservation, UTF-8 identifiers, malformed escapes, invalid UTF-8, empty fragments, CSS url() wrappers, and external-document references. Module-local render/parser regressions verify that #shared%C3%A9 resolves the XML-name-valid ID sharedé in all three modules; the parser matrix separately verifies that literal plus signs are preserved rather than converted to spaces. Malformed fragment escapes do not resolve a different target; Gradient and Pattern preserve their own valid content, while use paints no referenced instance.

These are source-level regression additions only. Do not mark runtime conformance or increase a measured protocol-coverage percentage until local Go tests and applicable independent-renderer comparisons have executed.


## CSS resource URL fragment audit (L561, 2026-12-16)

The CSS url() parser used by ClipPath, Mask, Marker, and Filter references is covered for quoted and unquoted local fragments, percent-encoded UTF-8 identifiers, literal-plus preservation, malformed percent escapes, and external-document rejection. New render regressions in the existing ClipPath, Mask, and Marker test files verify that a percent-encoded UTF-8 fragment resolves to the intended local resource. Existing image-element tests already establish that external image URLs are rejected, SVG data URIs are parsed as isolated documents, and nested image / feImage references are rejected.

This increment adds source-level regression evidence only. Runtime Go test execution and independent-renderer comparison remain pending; no protocol coverage percentage is inferred.

 
## feImage SVG Data URI metadata and encodings (L562, 2026-12-16)

Added TestSVGFilterFeImageDataURIMediaParametersAndEncodings to the existing feimage_reference_target_type_test.go. It checks SVG media-type charset parameters with both percent-encoded and Base64 payloads, and verifies each renders the expected opaque blue output. This closes a URI metadata/payload-format regression gap alongside the existing scheme/MIME case-insensitivity, malformed fragment, href/XLink precedence, and embedded-document security tests.

Source-level regression only: runtime Go tests and independent-renderer comparison remain pending. No protocol coverage percentage is inferred from unexecuted tests.


## feImage Data URI negative matrix (L563, 2026-12-16)

Added grouped negative integration coverage in the existing feimage_reference_target_type_test.go for missing data-URI separators, malformed MIME parameters, empty and unsupported media types, malformed percent escapes, invalid and truncated Base64, non-SVG XML payloads, and SVG/PNG MIME-payload mismatches. Added direct parseSVGDataURIHeader regressions for malformed RFC 2397 metadata. These tests assert malformed embedded resources fail rather than being rendered as valid feImage content.

The production decoder already applies strict Base64 decoding and embedded SVG resource-byte limits; no production behavior was changed in this increment. Runtime Go test execution, explicit byte-budget boundary tests, and independent-renderer comparison remain pending. No protocol coverage percentage is inferred.


## Embedded SVG Data URI byte-ceiling regressions (L564, 2026-12-16)

Added TestDecodeEmbeddedSVGDocumentRejectsOversizedPayloadsBeforeAccounting to the existing embedded_svg_resource_cleanup_test.go. It exercises payloads above the encoded-input ceiling for percent-encoded and Base64 SVG data URIs and asserts ErrInputTooLarge with no retained byte, pixel, or reference-stack accounting. The existing temporary_surface_budget_test.go already covers exact aggregate byte-budget acceptance, aggregate overflow rejection, and idempotent release.

These are source-level regression additions only; Go execution and independent-renderer validation remain pending. No coverage percentage is inferred.


## SVG Filter Primitive dependency graph inputs and results (L565, 2026-12-16)

Added TestSVGFilterDependencyPlanBuiltInInputsAndResultRedefinition to the existing filter_test.go. It checks that SourceGraphic, SourceAlpha, BackgroundImage, BackgroundAlpha, FillPaint, and StrokePaint are represented as terminal sources in the dependency graph, and that a repeated result name points to its latest preceding producer. The existing grouped dependency-plan tests already cover implicit CURRENT input, SourceGraphic as the omitted secondary input, merge-node dependencies, display:none exclusion, and forward/unresolved reference fallback.

No production change was made because the audited dependency planner already matches those tested rules. This is source-level regression coverage only; Go test execution and independent-renderer validation remain pending. No coverage percentage is inferred.


## feComponentTransfer channel mapping and defaults (L566, 2026-12-16)

Added TestParseComponentTransferChannelAndTypeDefaults to the existing filter_test.go. It verifies that feFuncR, feFuncG, feFuncB, and feFuncA map to their respective independent channels, and checks the omitted-parameter defaults for linear and gamma functions alongside identity and table function selection. Existing tests in the same file cover table/discrete boundaries, alpha-channel behavior, duplicate channel precedence, numeric-list grammar, invalid parameters, and public rendering.

This is source-level regression coverage only. Runtime Go tests and independent-renderer validation remain pending; no protocol coverage percentage is inferred.


## feMorphology radius grammar and zero-radius behavior (L567, 2026-12-16)

Added TestParseFilterMorphologyRadiusGrammar in filter_test.go to cover one-value and two-value radii, comma/whitespace separators, zero and fractional values, plus malformed, negative, non-finite, and excess-value rejection. Added TestSVGFilterMorphologyZeroRadiusIsIdentity to verify that zero radius preserves the original rendered pixel and does not expand its transparent neighborhood. Existing grouped tests cover erosion/dilation, anisotropic radii, alpha/color propagation, edges, transparent gaps, linearRGB, subregions, and allocation cleanup.

This increment adds source-level regression cases only; runtime Go tests and independent-renderer comparisons remain pending. No protocol coverage percentage is inferred.


## L568 — feConvolveMatrix defaults and kernel-list grammar (2026-12-16)

Added three grouped parser tests to the existing `filter_test.go`: `TestParseConvolveMatrixKernelListSVGNumberGrammar` covers comma-wsp, sign-delimited numbers, exponent signs, malformed separators, unsigned adjacency, and malformed suffixes; `TestParseConvolveMatrixDefaultsAndExplicitValues` checks omitted order, kernel-sum divisor, zero-sum/explicit-zero divisor fallback, zero bias, integer-center target defaults, duplicate edge mode, and explicit overrides; `TestParseConvolveMatrixOrderSignDelimitedAndMalformedForms` checks signed dimension separation and malformed/out-of-range forms. Existing target-bound, edge-mode, preserve-alpha, scalar-boundary, and kernel-resource tests remain in the same file. No new test file and no production change were needed because the parser already satisfies the audited cases.

This is source-level regression coverage only. Runtime Go tests and independent-renderer comparison remain pending; no protocol coverage percentage is inferred.

Next focused audit: `feConvolveMatrix` `order` and `kernelMatrix` lexical grammar, sign-delimited numbers and exponent signs, malformed separators and coefficient counts, plus divisor/bias defaults, target-center defaults, `edgeMode` default/accepted values, and `preserveAlpha` default/boolean grammar. Related `kernelUnitLength` tests remain grouped with the existing convolution cases in `filter_test.go`. Existing tests already cover maximum kernel bounds, non-square kernels, explicit target bounds, edge sampling, preserve-alpha rendering, malformed scalar values, and fractional kernel-unit sampling. This stage adds only missing source-level regression evidence unless the specification audit identifies a production mismatch. No new test file. Runtime execution and independent-renderer comparison remain pending; no coverage percentage is inferred.


## L569 — SVG 2 feConvolveMatrix mirror edge mode (2026-12-16)

Implemented the current Filter Effects editor-draft `edgeMode="mirror"` extension in `filter.go`. The edge-inclusive reflection helper is shared by integer convolution and fractional `kernelUnitLength` bilinear sampling; it supports non-zero/negative image origins, repeated reflections beyond the source extent, and one-pixel axes. The dependency-region analyzer remains conservative for mirror because samples can depend on the far side of the full input. Added grouped parser, mapping, integer-sampling, fractional-sampling, one-pixel, and public-render regressions to the existing `filter_test.go`; no new test file. README now identifies mirror as an SVG 2 Filter Effects editor-draft extension rather than an SVG 1.1 value.

Source-level implementation and regressions are committed on main. Local Go tests could not run because github.com DNS resolution failed while obtaining a checkout; GitHub Actions remains intentionally ignored. Independent-renderer comparison is pending.

L571 is the next planned audit: cross-check `feConvolveMatrix` and `feGaussianBlur` edge behavior, especially filter input dependency bounds, primitive subregions, and transformed sampling. Add only missing cases to the existing `filter_test.go`; no new test file.


## L570 — feGaussianBlur edgeMode (2026-12-16)

Implemented the four current editor-draft values `duplicate | wrap | mirror | none` for `feGaussianBlur`, with omitted `edgeMode` defaulting to `none`. The separable horizontal and vertical passes now share boundary index mapping; one-axis and two-axis paths are covered. `none` continues transparent-zero extension; duplicate clamps, wrap uses the opposite edge, and mirror uses edge-inclusive reflection. Validation runs before execution so empty primitive regions cannot bypass invalid-value checks. Existing premultiplied RGBA writes, sRGB/linearRGB conversions, temporary-surface budget, and release flow are retained. Six regression tests were added to existing `filter_test.go`; no new test file.

Specification distinction: `mirror` is in the 14 December 2026 Filter Effects Level 1 editor's draft, while the published 2018 Recommendation lists only `duplicate | wrap | none`. Runtime tests and independent-renderer comparison remain pending.


## L571 — cross-primitive filter edge conformance audit (planned, 2026-12-16)

Audit consistency of edge extension across `feConvolveMatrix` and `feGaussianBlur` after L569/L570. Verify SVG 1.1 published values separately from current Filter Effects editor-draft additions; cover defaults, invalid tokens, repeated extension over kernels wider than the source, one-pixel axes, non-zero bounds, premultiplied alpha, and primitive subregion clipping. Then inspect whether filter input-region/dependency calculations preserve all pixels that can be sampled by `wrap` and `mirror`. Add only missing focused regressions to the existing `filter_test.go`; no new test file. Runtime Go tests and independent-renderer comparison remain pending.


## L578 — Filter auxiliary-surface alias and reuse boundaries (2026-12-16)

Audited the filter primitive scratch lifecycle for in-place color-space conversion, Gaussian blur's two-pass intermediate, and multi-input operations. The current implementation allocates conversion and blur scratch surfaces separately from upstream named-result surfaces; the two-pass blur fully writes its horizontal intermediate before the vertical pass, and the shared color-space conversion helper supports the intentional in-place output conversion used by several primitives. The budget release callbacks are idempotent, so primitive-local cleanup and the enclosing deferred cleanup can safely overlap.

Added `TestSVGFilterAuxiliaryScratchReusePreservesInputs` to the existing `filter_test.go`. It reuses the same linear-conversion and Gaussian intermediate surfaces for two different non-origin source images, compares each result against a fresh-scratch oracle, and asserts that neither conversion nor blur mutates the upstream source. No production change was justified by this audit and no new test file was created.

This is source-level regression evidence only. Runtime Go tests, `go vet ./...`, and independent-renderer comparison remain pending; no protocol coverage percentage is inferred.

## L579 — Filter input dependency and default-input conformance (2026-12-16)

Audited the dependency planner, execution lookup, and SourceGraphic preallocation decision against the supported primitive input slots. Existing grouped tests already cover all built-in inputs, `feDisplacementMap`'s independent `in2`, omitted and explicit inputs, forward/unresolved result fallback, merge-node input lists, defined-empty named regions, repeated result names, and downstream consumers.

The audit found a concrete mismatch: `filterNeedsSourceGraphic` counted a leading `display:none` primitive when deciding whether the first rendered primitive needed the original SourceGraphic. Execution and dependency planning correctly skip hidden primitives. A hidden input-independent primitive followed by an `feOffset` with omitted `in` could therefore suppress SourceGraphic allocation even though the offset's actual default input is SourceGraphic. Updated the preallocation scan to skip `display:none` primitives, matching execution order, and added `TestSVGFilterHiddenPrimitiveDoesNotSuppressSourceGraphic` to the existing `filter_test.go` with both a direct decision assertion and a public Render pixel regression.

No new test file was created. This is source-level regression evidence only; runtime Go tests, `go vet ./...`, and independent-renderer comparison remain pending. No protocol coverage percentage is inferred.

## L580 — Filter input-region bounds for edge-extended sampling (2026-12-16)

Audited reverse input-region bounds for `feGaussianBlur` and `feConvolveMatrix`. `wrap` can sample from the opposite edge of the complete input and therefore remains explicitly unsupported by local bounds analysis. `none` uses transparent extension, `duplicate` clamps to the nearest edge, and `mirror` reflects samples within the source extent; all three have dependencies bounded by the transformed kernel support. The previous convolution analyzer conservatively rejected every non-`none` mode, and the Gaussian analyzer incorrectly treated `wrap` as local.

Updated `filterPrimitiveRequiredInputBounds` so Gaussian blur validates its edge mode, returns no local bound for `wrap`, and computes transformed support for `none`, `duplicate`, and `mirror`. Convolution now uses local kernel support for `duplicate` and `mirror`, retaining the full-input fallback for `wrap`. Expanded the existing `filter_test.go` convolution table and added `TestSVGFilterGaussianBlurRequiredInputBoundsByEdgeMode`, including invalid-token handling. No new test file was created, and analyzer output is still not used to crop allocations.

This is source-level implementation and regression evidence only. Runtime Go tests, `go vet ./...`, and independent-renderer comparison remain pending; no protocol coverage percentage is inferred.

L580 follow-up: expanded the same grouped `filter_test.go` matrix with rotated fractional-`kernelUnitLength` cases for convolution `duplicate` and `mirror`, plus a non-uniformly scaled Gaussian blur case. These assert the transformed local support rather than only identity-transform bounds.

Next: L581 — audit transformed blur/convolution dependency bounds at fractional kernel positions and primitive-subregion boundaries, including negative/non-zero origins and one-pixel inputs. Confirm the local support expansion remains conservative after inverse/forward transform rounding; add only missing cases to `filter_test.go` and keep allocation cropping disabled.


## L581 — Filter source integrity recovery (completed 2026-12-16)

The duplicated Filter implementation was consolidated in main commit 061c2d01402a83fac0ae3cc3e93fb5dad80c6807. The repeated file body was compared by function and the newest canonical copy was retained; the later-only blurEdgeIndex and gaussianBlurRGBAWithEdgeMode helpers were preserved. filter.go is now 4,229 lines with 104 unique top-level function declarations and no duplicate function names. The newer display:none SourceGraphic behavior, URI/data decoding checks, mirror convolution support, and L580 edge-mode bounds logic remain present.

The same recovery pass identified duplicate test function names in filter_test.go. The three color-interpolation cases and two raster preserveAspectRatio cases were renamed to unique descriptive names, preserving their distinct coverage. The file remains the single home for grouped Filter tests and no new test file was created. The post-cleanup scan counted 1,229 Test functions with no duplicate Test names.

GitHub Actions run 49815258736 failed after the source consolidation, but its job steps were empty and its log artifact was unavailable (BlobNotFound). The failure cause is unknown; no claim is made that this is only an infrastructure issue. Local go test/go vet and repository-wide declaration scans remain pending.

Next: L582 — perform repository-wide duplicate declaration and compile validation, then resume transformed Gaussian/convolution input-bound coverage for fractional kernelUnitLength, negative/non-zero origins, one-pixel axes, skew/rotation/non-uniform transforms, and primitive-subregion clipping. Keep allocation cropping disabled until actual sampling footprints are proven covered. Continue to group all filter cases in filter_test.go.


L581 follow-up — targeted test-symbol hygiene: further scans identified duplicate test declarations in background_test.go, filter_test.go, pattern_test.go, and feimage_reference_target_type_test.go. The declarations were renamed to unique names without dropping their distinct assertions or fuzz input models. The four affected files were rechecked together and have no duplicate Test/Fuzz/Example names. The full repository-wide declaration scan and executable Go validation remain pending; latest CI run 49817682271 failed with no available step details/logs, so its cause is unknown.


L582 progress — added skewed-transform dependency-bound regressions to the existing filter_test.go tables: fractional 5×3 mirror convolution at a negative, non-zero, one-pixel output origin, and Gaussian mirror blur under the same skewed transform. Expected rectangles include the bilinear sampling fringe. Allocation cropping remains disabled pending execution and independent sampling-footprint verification.

L582 follow-up (2026-12-16): added a grouped fractional anisotropic Gaussian dependency-bound matrix to the existing `filter_test.go`. It covers quarter-turn, skew, and non-uniform-scale transforms, negative/non-zero origins, one-pixel output rectangles, and zero-axis/zero-deviation boundaries. The cases assert transformed `ceil(3*sigma)` support with outward integer rounding. No new test file was added, no production change was justified, and allocation cropping remains disabled. This is authored source-level evidence only; repository-wide declaration validation, gofmt, Go execution, and independent-renderer comparisons remain outstanding.

L582 follow-up (2026-12-16): added `TestSVGFilterConvolveFractionalTransformedInputBounds` in the existing `filter_test.go`. The 5×3 mirror-kernel matrix exercises fractional anisotropic `kernelUnitLength` under quarter-turn, skew, and non-uniform scale transforms, using one-pixel output rectangles and a negative origin. Expected bounds include the bilinear interpolation fringe. No new test file was added, and allocation cropping remains disabled. Source-level evidence only; runtime execution and reference comparison remain pending.

L582 follow-up (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedExpandsBlurAfterSubregionClip` to the existing `filter_test.go`. It verifies explicit primitive-subregion clipping precedes reverse Gaussian dependency expansion for fractional anisotropic blur, including a full request and a narrow partial intersection. SourceGraphic dependency bounds are asserted separately from the clipped primitive output. No new test file was added; execution and renderer comparison remain pending.

L582 follow-up (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedExpandsConvolveAfterSubregionClip` to the existing `filter_test.go`. It verifies that explicit primitive-subregion clipping precedes reverse dependency expansion for a fractional anisotropic 3×3 mirror convolution, and that SourceGraphic bounds include the bilinear sampling fringe. Both full and narrow partial requests are covered. No new test file was added; runtime execution and independent renderer comparison remain outstanding.

L582 follow-up (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedTracksBothDisplacementInputs` to the existing `filter_test.go`. It verifies distinct reverse bounds for `feDisplacementMap`: the primary source is expanded by scale plus the bilinear fringe, while the secondary map is limited to the requested output. Both are intersected with their named producer subregions after clipping to the explicit displacement primitive subregion. Runtime execution and independent renderer comparison remain outstanding.

L582 follow-up (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedPropagatesBlurIntoDisplacementSource` to the existing `filter_test.go`. It checks the reverse dependency chain from a clipped DisplacementMap output, through its expanded primary dependency, into a named Gaussian Blur result and onward through the blur kernel to the original producer. The secondary map input remains output-sized and independent. Runtime execution and independent renderer comparison remain outstanding.


Filter dependency-analysis follow-up (2026-12-16): `filter_test.go` now covers the aliased-input case where both `feDisplacementMap` `in` and `in2` resolve to the same named result. The expected producer region is the union of the expanded primary source sampling footprint and the output-sized secondary displacement-map footprint, clipped to the producer's primitive subregion. This is source-level regression coverage only; it does not establish runtime acceptance or increase a published SVG conformance percentage.


Filter dependency-analysis follow-up (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedPropagatesBlurThroughMerge` in the existing `filter_test.go`. It checks reverse propagation from a clipped `feMerge` output across two named producers: a Gaussian-blurred branch expands its upstream raw-source requirement by kernel support, while a second flood branch remains output-sized and clipped to its own producer subregion. This is source-level regression coverage only; it does not establish runtime acceptance or a numeric SVG conformance percentage.


Filter dependency-analysis follow-up (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedPropagatesDisplacementThroughMerge` in the existing `filter_test.go`. It verifies a merge consuming a named `feDisplacementMap` output and a second producer, with distinct reverse requirements for the expanded primary source and output-sized secondary displacement map. This is source-level regression coverage only; it does not establish runtime acceptance or a numeric SVG conformance percentage.


Filter dependency-analysis follow-up (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedPropagatesAcrossNestedMerges` in the existing `filter_test.go`. It checks reverse region propagation through an outer `feMerge`, an inner named `feMerge` result, and both leaf inputs. This is source-level regression coverage only; it does not establish runtime acceptance or a numeric SVG conformance percentage.


Filter dependency-analysis follow-up (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedMergeCurrentAndNamedInputs` in the existing `filter_test.go`. It covers a single `feMerge` combining an omitted `feMergeNode` input (CURRENT) with an explicit earlier named result, verifying reverse region propagation to both producers. This is source-level regression coverage only; it does not establish runtime acceptance or a numeric SVG conformance percentage.


Filter dependency-analysis follow-up (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedUnionsSourceGraphicAndAlpha` in the existing `filter_test.go`. It checks that a displacement map's `SourceGraphic` primary input and `SourceAlpha` secondary map input, which share the built-in source sentinel, retain the union of their different required regions. This is source-level regression coverage only; it does not establish runtime acceptance or a numeric SVG conformance percentage.


Filter dependency-analysis follow-up (2026-12-16): added `TestSVGFilterRequiredPrimitiveInputRegionsClippedDropShadowUnionsDirectAndShadowInputs` to the existing `filter_test.go`. It checks that reverse analysis unions the direct source needed by `feDropShadow` compositing with the offset/anisotropically blurred source footprint, then clips the result to the named producer's non-zero subregion. Positive/negative offset directions are covered. This is source-level regression coverage only; local Go execution and reference-renderer comparison remain pending, and no numeric SVG conformance percentage is inferred.


Filter dependency-analysis follow-up (2026-12-16): implemented non-local `feTile` reverse input-region analysis and added `TestSVGFilterRequiredPrimitiveInputRegionsClippedUsesFullFeTileSourceRegion` to the existing `filter_test.go`. The regression covers named-result, CURRENT, built-in SourceGraphic, and empty named-result inputs; the required source region is the complete resolved tile input region, not the requested output rectangle. This is source-level implementation and regression coverage only; runtime Go execution and reference-renderer comparison remain pending.


Filter dependency-analysis follow-up (2026-12-16): extended reverse input-region analysis for `feGaussianBlur edgeMode="wrap"` and `feConvolveMatrix edgeMode="wrap"`. Wrapped sampling now requests the complete resolved producer subregion (or full filter region for built-in inputs), rather than an unsafe local kernel expansion. Added `TestSVGFilterRequiredPrimitiveInputRegionsClippedUsesFullWrappedSamplingInput` to the existing `filter_test.go` for named/CURRENT Gaussian inputs and named/built-in ConvolveMatrix inputs. This is source-level implementation and regression coverage only; runtime Go execution and reference-renderer comparison remain pending.


Filter dependency-analysis follow-up (2026-12-16): added `TestSVGFilterPrimitiveRequiredInputBoundsDropShadowShearedNegativeOrigin` to the existing `filter_test.go`. It covers a negative-origin output under a sheared affine transform with non-zero offset and anisotropic blur, verifying the required source rectangle conservatively unions the direct and transformed shadow dependencies. Runtime Go execution and independent-renderer comparison remain pending.


Filter dependency-analysis follow-up (2026-12-16): added grouped sheared-transform reverse-bound cases for fractional `feMorphology`, `feDisplacementMap` (including its bilinear sampling fringe), and fractional `feOffset` at negative origins. These extend source-level test coverage in the existing `filter_test.go`; no runtime conformance result is claimed.


Filter Effects edge-extension follow-up (2026-12-16): added a grouped Gaussian Blur regression for all four edge modes on a one-pixel-wide, non-zero-origin source. The test checks separable sampling output and the corresponding reverse dependency rectangle, including full-input fallback for `wrap`. Added to the existing `filter_test.go`; no separate test file was created. Runtime Go test and independent renderer results are not yet available.


## Filter Effects dependency-analysis status — 2026-12-16 (L586 in progress)

- Reverse input-region analysis now has explicit coverage for `feTile` complete-source sampling, wrapped `feGaussianBlur`/`feConvolveMatrix` inputs, and transformed local footprints for `feDropShadow`, `feMorphology`, `feDisplacementMap`, and `feOffset`.
- Grouped regressions remain in `filter_test.go`. Current additions are source-authored; runtime execution and independent renderer comparisons are not recorded as passed.
- L586 still needs the full edge-extension matrix and graph/fan-out verification. L587 is planned for a focused audit of `feBlend`, `feComposite`, and `feMerge` input-region unions, including shared producers and clipped/disjoint subregions.
- This is an implementation-progress note, not a numeric conformance score. Do not infer 100% coverage from the number of regression cases.


L586 follow-up (2026-12-16): added a grouped multi-input producer-region matrix to the existing `filter_test.go` for `feBlend`, `feComposite`, and repeated aliases in Blend/Merge. It checks that each input edge is independently clipped to its producer subregion and that repeated references accumulate on the shared producer. Source-level only; runtime and reference-renderer validation remain pending.


L586 correction (2026-12-16): the subregion-aware reverse dependency analysis now preserves complete input domains for `feTile`, wrapped `feGaussianBlur`, and wrapped `feConvolveMatrix`, then clips to the resolved producer region. The previous implementation only handled these non-local sampling cases in the unclipped analysis path. Existing grouped tests now include `feTile` and Blend's omitted-input defaults (CURRENT and SourceGraphic). Runtime execution and independent-renderer validation remain outstanding.


L587 implementation started (2026-12-16): added a shared-producer fan-in regression to `filter_test.go`. A single named result feeds both a direct Blend input and an Offset→Blend chain; the asserted required region is the union of both dependency paths. This checks region accumulation across distinct edges. Runtime and independent-renderer validation remain pending.


L587 follow-up (2026-12-16): the grouped `filter_test.go` matrix now covers a five-edge Merge fan-in containing distinct named producers, a producer with an empty subregion, a repeated named alias, and SourceGraphic. Expected dependency regions are asserted independently, including empty-region retention and built-in input clipping. This remains unexecuted source coverage until Go test and renderer validation are run.


L587 nested fan-in follow-up (2026-12-16): added a regression for a shared producer consumed directly by `feBlend` and indirectly through `feOffset`→`feMerge`→`feBlend`. It asserts the union of direct and translated dependency rectangles at the original producer. Source-authored only; Go execution and independent renderer validation remain outstanding.


L587 fallback-region coverage (2026-12-16): grouped regression now verifies both first-primitive forward-reference fallback to SourceGraphic and later unresolved-result fallback to CURRENT/previous producer, including producer-subregion clipping. No new test file was added. Tests are authored but not yet executed.

Filter dependency-analysis follow-up (2026-12-16, L588): added `TestSVGFilterRequiredPrimitiveInputRegionsMergeFallbackMatrix` to the existing `filter_test.go`. The grouped cases cover a first-primitive forward reference falling back to SourceGraphic, a later unresolved MergeNode name falling back to CURRENT, and an omitted MergeNode input defaulting to CURRENT; producer-subregion clipping is asserted for the latter two. This is source-level regression coverage only. Go execution, `go vet ./...`, declaration audit, and independent renderer comparison remain pending; no numeric conformance percentage is inferred.

Filter dependency-analysis follow-up (2026-12-16, L589): added `TestSVGFilterRequiredPrimitiveInputRegionsSecondaryFallbackMatrix` to the existing `filter_test.go`. The grouped matrix covers first-primitive forward `in2` references falling back to SourceGraphic and later unresolved `in2` references falling back to CURRENT for `feBlend`, `feComposite`, and `feDisplacementMap`; it asserts the secondary dependency remains distinct from a separately named primary producer. This is source-level coverage only; Go execution and independent renderer comparison remain pending. No numeric conformance percentage is inferred.

Filter dependency-analysis follow-up (2026-12-16, L590): added `TestSVGFilterRequiredPrimitiveInputRegionsSecondaryDefaultAndBuiltInAliases` to the existing `filter_test.go`. The matrix covers omitted and whitespace-only `in2` defaults for Blend, Composite, and DisplacementMap, SourceGraphic/SourceAlpha sharing the built-in region bucket, and separation of built-in dependencies from named producers. This is source-level coverage only; Go execution and independent renderer comparison remain pending. No numeric conformance percentage is inferred.

Filter dependency-analysis follow-up (2026-12-16, L591): added `TestSVGFilterDependencyPlanPreservesBuiltInInputIdentityMatrix` to the existing `filter_test.go`. It covers all six built-in filter input keywords through Blend and MergeNode dependency planning, asserting preserved input identity/slot and external-source indexing. It cross-checks source-surface discovery for SourceGraphic/SourceAlpha versus backdrop and paint inputs. Source-level coverage only; Go execution and independent renderer comparison remain pending. No numeric conformance percentage is inferred.

Filter Effects follow-up (2026-12-16, L592): added `TestBackgroundAlphaSnapshotPreservesAlphaOnlyAcrossNonZeroBounds` to the existing `filter_test.go`. It exercises BackgroundAlpha as a mask over non-zero-origin bounds for transparent, partially transparent, and opaque backdrop pixels; it also checks backdrop immutability and temporary-surface/recursion cleanup. This is source-level regression coverage only; Go execution and independent renderer comparison remain pending. No numeric conformance percentage is inferred.

Filter Effects follow-up (2026-12-16, L593): added `TestFilterPinsBothBackdropInputsAcrossNestedFeImageReads` to the existing `filter_test.go`. The outer Filter snapshots both BackgroundImage and BackgroundAlpha, invokes a nested feImage whose referenced element reads both backdrop inputs in its own Filter, then compares the outer post-nested reads with the saved pre-nested results. This adds source-level coverage for both backdrop keywords across nested rendering; Go execution and independent renderer comparison remain pending. No numeric conformance percentage is inferred.

Filter Effects follow-up (2026-12-16, L594): added `TestNestedFeImageBackdropReadFailureRestoresSnapshotAndCanRetry` to the existing `filter_test.go`. The outer Filter resolves both BackgroundImage and BackgroundAlpha before nested feImage rendering; the nested Filter reads both inputs and then fails. The test checks backdrop immutability, background-context identity, temporary-surface cleanup, recursion-stack unwind, and a retry using the same render state after removing only the injected failure. This is source-level regression coverage; Go execution and independent renderer comparison remain pending. No numeric conformance percentage is inferred.


## L144 — Marker reference coordinates in non-square viewBox space (2026-12-17)

Added `TestMarkerReferenceCoordinatesWithNonSquareViewBox` to the existing `marker_test.go`. The grouped matrix uses a non-zero-origin 2:1 viewBox fitted into a non-square marker viewport and compares percentage and keyword reference coordinates with equivalent absolute marker-content coordinates. It covers xMinYMin meet, xMaxYMax meet, xMidYMid slice, and preserveAspectRatio none.

Status: regression authored; execution and independent-renderer comparison are pending. This is not a numeric global SVG coverage claim. Continue with L145's marker viewport percentage basis and transformed/nested-host cases; keep all marker tests grouped in `marker_test.go`.


L145 progress (2026-12-17): `marker_test.go` now includes a nested-SVG marker viewport percentage regression. The fixture distinguishes the nested user viewport's viewBox dimensions from the physical nested viewport and compares percentage dimensions against equivalent absolute lengths under a transformed host. Runtime and independent-renderer validation remain pending.


L145 follow-up (2026-12-17): added grouped cases for markerWidth/markerHeight percentages against a nested SVG viewport without viewBox, transformed host geometry, and font-relative `refX/refY` (`em` relative to marker font size, `rem` relative to root font size). These are source-level regression additions, not verified conformance claims.


L145 progress (2026-12-17): grouped direct Marker reference-coordinate tests now include negative and overflow percentages/absolute coordinates. A separate characterization test records the current `ex` half-em approximation and is explicitly not counted as SVG font-metric conformance. No numeric global coverage percentage is inferred.


L145 progress (2026-12-17): added absolute pixel-position assertions for negative and greater-than-100% `refX` values, complementing helper-level coordinate checks and metamorphic percentage/absolute parity tests. Source-authored only; no global coverage percentage is inferred.


L145 progress (2026-12-17): absolute pixel probes now cover out-of-range `refX` and `refY` percentages, including viewport clipping behavior on the vertical axis. The new tests are source-authored and not yet executed.


L145 investigation (2026-12-17): expanded the `ex` characterization matrix across different marker and root font sizes. The current approximation scales with the marker's computed font size (`0.5em`) and is independent of the root font size; this still does not establish actual font x-height conformance. Repository inspection found no existing font x-height metric interface to reuse. Do not replace the approximation with a guessed universal ratio; exact support needs a font backend/metric contract and dedicated font fixtures.


L145 progress (2026-12-17): expanded marker overflow inheritance coverage to exercise parent values produced by stylesheet cascade, plus parent `initial`/`unset` CSS-wide keywords. This specifically checks that `overflow: inherit` on a marker resolves the parent's computed behavior rather than only a presentation attribute. Runtime tests remain pending.


L145 progress (2026-12-17): added `TestMarkerViewportPercentagesAbsolutePixelProbes` to the existing `marker_test.go`. The fixture independently pins the 50% marker viewport to a 40×30 user-space region on an 80×60 root viewport, asserting interior red pixels and transparent pixels immediately beyond the right, top, and bottom bounds. This supplements percentage/absolute parity tests with absolute raster coordinates. Source-authored only; focused/full Go tests, `go vet ./...`, declaration audit, and independent renderer/version comparison remain required. Keep all Marker coverage grouped in `marker_test.go`.


L145 progress (2026-12-17): added `TestMarkerViewportPercentagesUseRootViewBoxDimensions` to the existing `marker_test.go`. The fixture uses a non-zero-origin root viewBox (`10 20 80 60`) mapped to a 160×120 output and asserts absolute inside/outside pixels for 50% marker viewport dimensions. The expected marker viewport is 40×30 root user units (80×60 output pixels), so this checks the percentage basis through the root viewBox mapping rather than only on a no-viewBox root. Source-authored only; runtime execution and independent renderer/version comparison remain required.


L145 progress (2026-12-17): added `TestMarkerViewportDimensionsScaleWithStrokeWidthAbsolutePixels` to `marker_test.go`. A 4×4 marker viewport under `markerUnits="strokeWidth"` and host `stroke-width="2"` is checked with absolute raster probes for the expected 8×8 scaled viewport, including right and bottom transparent edge controls. The host path is unpainted so the probes isolate marker output. Source-authored only; execute focused/full Go tests and compare these exact pixels with a named independent SVG renderer/version before acceptance.


L145 progress (2026-12-17): added `TestMarkerReferenceFontRelativeCoordinatesUseCascadedFontSizes` alongside the existing marker reference-coordinate tests in `marker_test.go`. It compares `2em`/`1rem` placement against equivalent absolute coordinates while marker and root font sizes come from CSS rules, exercising computed style rather than presentation attributes alone. This remains source-authored until Go test execution and independent renderer comparison are recorded; `ex` still uses the documented half-em approximation and is not claimed conformant.


L145 progress (2026-12-17): added `TestMarkerPatternTileGradientComposesWithinViewport` to the existing `marker_test.go`. It exercises a user-space gradient painted through a user-space Pattern tile inside Marker content, with red-dominant and blue-dominant interior probes and a transparent probe beyond the Marker viewport. This adds a focused Marker × Pattern × Gradient composition case; it is source-authored only until runtime execution and independent renderer/version comparison are completed.

## Marker host clipping follow-up — L146

Added `TestTransformedHostClipPathRestrictsMarkerPaint` to the existing consolidated `marker_test.go` suite. The fixture applies a `userSpaceOnUse` clipPath to the marker-referencing path and translates that host element. It checks both a marker pixel retained inside the transformed clip and a neighboring marker pixel excluded beyond the clip edge.

This extends the prior L145 host-clip regression from an untransformed host to transformed host coordinates, exercising the composition of host transform, marker placement, and host clipping without creating another test file. Status: **Implemented — unverified**. The source-level regression is committed; focused and full Go tests plus independent-renderer comparison remain outstanding. GitHub Actions CI failures remain waived for development progress only and are not treated as passing validation.

Next marker slice: add a compact matrix for host clipping under nested group transforms and compare direct-path versus `use`-instantiated marker hosts. Keep these cases in `marker_test.go`; do not split the same marker module across additional files unless a genuinely separate subsystem requires it.

## Marker nested-group clipping and use parity — L147

Added `TestNestedGroupTransformClipsDirectAndUseMarkerHostsEqually` to the existing `marker_test.go`. The fixture nests two translated groups, applies a user-space clip to the inner group, and paints the same marker either from a direct path or from a `use` instance referencing a path in defs. It compares every output pixel between both forms and separately checks a retained marker pixel inside the transformed clip and a transparent pixel outside it.

Status: **Implemented — unverified**. This extends L146 from a transformed host element to inherited clipping through nested group transforms and checks direct-path/`use` parity. Runtime execution and independent renderer comparison remain required; no conformance percentage is inferred from test presence.

## Transformed use-ancestor Marker clipping — L148

Added `TestTransformedUseAncestorPreservesNestedMarkerHostClip` to the existing `marker_test.go`. It compares a directly rendered transformed group hierarchy with the same hierarchy instantiated through a transformed `use` referencing a group in defs. Both forms contain nested group transforms, a `userSpaceOnUse` clipPath on the marker host's ancestor, and an end marker extending beyond the clip. The test compares every output pixel and probes one retained red marker pixel and one transparent pixel outside the clip.

Status: **Implemented — unverified**. This is source-level coverage only; focused/full Go test execution and independent renderer comparison remain outstanding. No protocol coverage percentage is inferred from the presence of this test.

## Marker host Mask composition — L149

Added `TestHostMaskRestrictsMarkerPaint` to the existing `marker_test.go`. The marker-referencing path has an alpha mask in user-space coordinates; the marker extends beyond the mask region. The test verifies an opaque red marker sample inside the mask and transparency beyond the mask region, specifically exercising whether host-level Mask composition includes marker paint.

Status: **Implemented — unverified**. Runtime execution and independent SVG renderer comparison remain outstanding. Existing marker-descendant Mask tests cover masking content inside a Marker; L149 adds the complementary host-level case.

## Marker host ClipPath and Mask intersection — L150

Added `TestHostClipPathAndMaskIntersectOnMarkerPaint` to the existing `marker_test.go`. The referencing path applies both a user-space ClipPath and an alpha Mask whose regions overlap only partially across the marker. The test probes an opaque marker pixel in the intersection, a transparent pixel excluded by the Mask, and a transparent pixel excluded by the ClipPath, so each host effect is independently observable.

Status: **Implemented — unverified**. This remains source-level coverage until the focused and full Go suites execute and the fixture is compared with an independent SVG renderer.

## Nested SVG viewport clipping of Marker paint — L151

Added `TestNestedSVGViewportClipsMarkerPaint` to the existing `marker_test.go`. A marker extends beyond a nested `svg` element's viewport. The regression checks an opaque red sample inside the nested viewport and transparent samples immediately beyond and farther outside its right edge.

Status: **Implemented — unverified**. The fixture is source-level evidence only; focused/full Go test execution and independent SVG renderer comparison are still required. This case targets the outer nested-SVG viewport clip, distinct from the Marker element's own viewport overflow behavior.

## Nested SVG viewport overflow and Marker paint — L152

Added `TestNestedSVGViewportOverflowVisiblePreservesMarkerPaint` to `marker_test.go`. The same Marker fixture is rendered with nested SVG `overflow="hidden"` and `overflow="visible"`. Both must retain paint inside the nested viewport; the sample just beyond its edge must be transparent for hidden and opaque red for visible.

Status: **Implemented — unverified**. Runtime tests and independent renderer comparison remain outstanding.

## Nested SVG and Marker overflow composition — L153

Added `TestNestedSVGAndMarkerOverflowCompose` to `marker_test.go`. Its four-case matrix independently varies nested SVG `overflow` and Marker `overflow`. Pixel probes check content beyond the nested SVG viewport but still within the Marker viewport, and content beyond the Marker viewport itself. This distinguishes the outer viewport clip from the Marker-local overflow clip, including the case where both are visible.

Status: **Implemented — unverified**. The expected pixel behavior has not yet been confirmed by executing the Go test or comparing an independent SVG renderer.

## use-instantiated Marker host in nested SVG viewport — L154

Added `TestUseInstantiatedMarkerHostRespectsNestedSVGViewport` to `marker_test.go`. It renders equivalent direct-path and `<use>`-instantiated Marker hosts inside a nested SVG viewport, compares every output pixel, and checks that Marker paint remains visible inside the viewport but is clipped immediately beyond its edge.

Status: **Implemented — unverified**. Go test execution and independent SVG renderer comparison remain outstanding.

## symbol-instantiated Marker host in nested SVG viewport — L155

Added `TestSymbolInstantiatedMarkerHostRespectsNestedSVGViewport` to `marker_test.go`. It compares a direct Marker-bearing path with the same path instantiated through a `symbol`/`use` pair inside a nested SVG viewport. The test checks full-image pixel parity and verifies that marker paint is retained inside, but clipped outside, the nested viewport.

Status: **Implemented — unverified**. Runtime execution and independent SVG renderer comparison remain outstanding.

## Transformed symbol/use Marker host in nested SVG viewport — L156

Added `TestTransformedSymbolMarkerHostRespectsNestedSVGViewport` to the existing `marker_test.go`. It compares direct Marker-bearing path paint with the same path instantiated through `symbol`/`use` beneath a transformed group inside a nested SVG viewport. The test compares the complete raster and pins an opaque red interior sample plus a transparent sample beyond the nested viewport's right edge.

Status: **Implemented — unverified**. The regression is source-authored only: focused/full Go test execution and comparison with a named independent SVG 2 renderer/version remain required. The test does not independently establish all transform-ordering or symbol viewBox edge cases.

## Marker host with transform on symbol use element — L157

Added `TestSymbolMarkerUseElementTransformRespectsNestedSVGViewport` to the existing `marker_test.go`. It compares a direct Marker-bearing path beneath a transformed group with the equivalent path instantiated through a `symbol` whose `<use>` element carries the transform. Full-image parity and absolute interior/exterior nested-viewport probes are included.

Status: **Implemented — unverified**. This is source-authored coverage only. Focused/full Go tests and independent SVG 2 renderer comparison remain outstanding; parity does not by itself prove normative transform ordering.

## Symbol/use Marker host ClipPath and Mask composition in nested viewport — L158

Added `TestSymbolMarkerUseHostClipMaskComposeInNestedViewport` to the existing `marker_test.go`. It compares a direct Marker-bearing path under a transformed group with an equivalent `symbol` instance whose `<use>` host carries the same transform, user-space ClipPath, and alpha Mask. Full-raster parity is checked, followed by independent probes for the ClipPath/Mask intersection, Mask exclusion, ClipPath exclusion, and the nested SVG viewport edge.

Status: **Implemented — unverified**. This is source-authored coverage only. Focused/full Go tests and comparison with a named independent SVG 2 renderer/version remain required; parity and authored pixel probes do not constitute conformance acceptance.

## Non-zero-origin symbol viewBox with transformed Marker host ClipPath/Mask — L159

Added `TestSymbolMarkerUseHostClipMaskWithNonZeroViewBox` to the existing `marker_test.go`. It compares a direct-path control with a `symbol`/`use` instance whose symbol viewBox has a non-zero origin. The use host carries a transform, user-space ClipPath, and alpha Mask inside a nested SVG viewport. Full-raster parity and independent probes cover the retained intersection, Mask exclusion, ClipPath exclusion, and viewport boundary.

Status: **Implemented — unverified**. Runtime Go tests and independent SVG 2 renderer comparison remain outstanding. This test adds a non-zero-origin viewBox case but does not establish every transform-order permutation.

## Non-uniform symbol viewport mapping and rotated Marker host clipping — L160

Added `TestSymbolMarkerUseHostClipMaskWithNonUniformViewportAndRotation` to `marker_test.go`. The symbol uses a non-zero-origin 8×4 viewBox instantiated into a 10×4 use viewport, followed by a rotated use-host transform. Host user-space ClipPath and alpha Mask are applied inside a nested SVG viewport. The test compares the complete direct and symbol-instance rasters, requires opaque Marker pixels in the intersection, and probes Mask, ClipPath, and nested-viewport exclusions.

Status: **Implemented — unverified**. The fixture is source-authored only. Focused/full Go test execution and independent SVG 2 renderer comparison remain required; the existence of red pixels and parity does not alone establish exact transformed boundary conformance.

## CSS cascade on symbol/use Marker host ClipPath and Mask — L161

Added `TestSymbolMarkerUseHostClipMaskCSSCascade` to the existing `marker_test.go`. Four cascade cases cover stylesheet declarations, inline normal overrides, stylesheet `!important` overriding inline normal, and inline `!important` overriding stylesheet `!important`. Both the direct-path control and symbol/use instance receive the same host class/style. Each case compares full raster output and probes an expected retained intersection pixel plus an excluded pixel.

Status: **Implemented — unverified**. CSS selector/cascade support for these exact declarations must be confirmed by executing the Go test; focused/full tests and independent SVG 2 renderer comparison remain required. CSS-wide keywords and inherited computed-value cases are still open.

## CSS-wide ClipPath/Mask keywords on symbol/use Marker host — L162

Added `TestSymbolMarkerUseHostClipMaskCSSWideKeywords` to the existing `marker_test.go`. The table covers `initial` on ClipPath while Mask remains active, `unset` on non-inherited Mask while ClipPath remains active, explicit `inherit` from a parent with computed URL values, and `revert` for both properties. Direct-path and symbol/use outputs are compared across the full raster with retained/excluded pixel probes.

Status: **Implemented — unverified**. Runtime CSS cascade behavior for these declarations is not yet confirmed. Focused/full Go tests and independent SVG 2 renderer comparison remain required; CSS origin rollback semantics must be checked before conformance acceptance.

## CSS custom properties for symbol/use Marker host ClipPath/Mask — L163

Added `TestSymbolMarkerUseHostClipMaskCSSVariables` to the existing `marker_test.go`. Three cases cover custom properties declared on an ancestor, local custom-property overrides on the use host, and missing variables resolved through URL fallbacks in `var()`. Each case compares direct and symbol/use full-raster output and checks retained/excluded pixels.

Status: **Implemented — unverified**. Runtime custom-property substitution, URL token handling, and fallback semantics must be confirmed by running the test. Focused/full Go tests and independent SVG 2 renderer comparison remain required.


## Marker directionality at moveto boundaries and closed seams — L490

Added `TestMarkerOrientationZeroLengthDirectionsStayWithinSubpathAndWrapClosedSeams` to the existing `marker_test.go`. The grouped cases check that a fully degenerate open subpath uses the positive X-axis fallback rather than borrowing a direction from a later moveto subpath, that the following subpath uses its own direction, and that start/end marker orientation at a closed seam wraps across repeated zero-length segments within that closed subpath only.

The expected behavior is based on [SVG 2 Paths, §9.4 Path directionality](https://www.w3.org/TR/SVG/paths.html#PathDirectionality) and [§9.5.3 Zero-length path segments](https://www.w3.org/TR/SVG/paths.html#ZeroLengthPathSegments).

Status: **Implemented — unverified**. Source coverage is authored, but gofmt, focused/full Go tests, vet, and independent SVG renderer comparison have not been run. No production behavior is claimed as verified.


## Parser-generated curve tangents around zero-length marker segments — L491

Added TestMarkerOrientationUsesParserCurveTangentsAcrossZeroLengthSegments to the existing marker_test.go. The table exercises parser-generated tangent arrays for zero-length cubic and quadratic segments at an open-subpath start, an interior zero-length cubic between horizontal and vertical segments, and a non-zero cubic with coincident control points. It feeds the parsed vertices/incoming/outgoing metadata into the marker orientation resolver to check the expected direction inheritance and bisector behavior.

Status: **Implemented — unverified**. Tests are authored but have not been run; gofmt, focused/full Go tests, vet, and independent SVG renderer comparison remain outstanding. No production change is claimed.


## Degenerate elliptical arc marker directionality — L492

Updated path.go so an SVG arc whose endpoint equals its current point is omitted from marker vertex/tangent metadata, matching the SVG 2 arc rule. Zero-radius arcs continue to use the straight-line fallback. Added TestMarkerOrientationArcDegeneraciesFollowSVGPathRules to the existing marker_test.go, covering horizontal and vertical zero-radius arcs plus a coincident-endpoint arc embedded between ordinary line segments.

Status: **Implemented — unverified**. Production and regression changes are committed in source, but gofmt, focused/full Go tests, vet, and independent SVG renderer comparison have not been run.


## Elliptical arc tangent flag-matrix oracle — L493

Corrected the existing parameterized ellipse derivative test in marker_test.go: reverse traversal from 20° to 100° is the 280° arc, so its large-arc flag must be true. This makes the expected independently parameterized ellipse derivative consistent with the selected SVG arc, rather than mixing a small-arc flag with a large-arc expected tangent.

Status: **Test fixture corrected — unverified**. No production change was made. Test execution, gofmt, and vet remain outstanding.


## Semicircle-boundary and scale-stability arc tangent coverage — L494

Added TestArcMarkerTangentsRemainStableNearSemicircleAcrossScales to marker_test.go. It compares analytic endpoint tangents against independent rotated-ellipse derivatives for arcs just below and above 180 degrees, in both sweep directions, at scales 1e-150, 1, and 1e150. Assertions use normalized cross/dot products so they compare direction rather than absolute derivative magnitude.

Status: **Implemented — unverified**. No production change was made. Tests, formatting, vet, and independent renderer comparison have not been run.


## Highly eccentric elliptical arc marker tangents — L495

Added TestArcMarkerTangentsRemainStableForHighlyEccentricEllipses to marker_test.go. It checks endpoint direction for wide and tall ellipses with a 1e12 major/minor radius ratio, rotated orientations, and endpoints close to ellipse extrema. The expected directions are computed independently from the ellipse parameterization.

Status: **Implemented — unverified**. No production code change was made. Formatting, Go tests, vet, and independent renderer comparison remain outstanding.


## Automatic elliptical arc radii-correction boundary — L496

Added two tests in existing module test files: TestCorrectArcRadiiAtChordFeasibilityBoundary in path_parser_test.go checks the radius correction factor just below, at, and just above the feasibility boundary; TestArcMarkerTangentsRemainFiniteAcrossRadiiCorrectionBoundary in marker_test.go checks finite, nonzero endpoint tangents for both sweep directions with rotated eccentric geometry.

Status: **Implemented — unverified**. No production code change was made. gofmt, focused/full tests, vet, and independent renderer comparison remain outstanding.


## Rotated two-component arc radii correction — L497

Added TestCorrectArcRadiiForTwoComponentRotatedChords in path_parser_test.go and TestArcMarkerTangentsRemainFiniteForRotatedCorrectionComponents in marker_test.go. Coverage includes balanced normalized components, x-dominant and y-dominant components, rotated endpoint chords, both sweep directions, and radius ratios up to 1e240. The expected correction factor uses an independent hypot calculation over fixture-normalized coordinates to avoid test-oracle underflow.

Status: **Implemented — unverified**. No production change was made. Formatting, Go tests, vet, and independent renderer comparison remain outstanding.


## Extreme eccentricity marker tangent fallback — L498

A numerical edge case was identified in arcEndpointTangents: common-scale normalization can underflow the minor normalized radius to zero, causing the generic arc-center calculation to return zero endpoint directions even for exact major-axis diameter arcs with well-defined tangents.

Added a narrow analytic fallback for exact major-axis diameter cases in both axis orientations, plus TestArcMarkerTangentsSurviveExtremeEccentricScaling in marker_test.go. The test covers both sweep directions, unit tangent magnitude, opposite endpoint directions, and radius ratios of 1e600.

Status: **Implemented — unverified**. The fallback is intentionally limited to exact major-axis diameter geometry; general near-diameter extreme-eccentricity arcs remain for L499. Formatting, Go tests, vet, and independent renderer comparison remain outstanding.


## Near-diameter extreme-eccentricity arc tangents — L499

Added an ellipse-space fallback in arcEndpointTangents for cases where common-scale normalization underflows the minor normalized radius. The fallback derives endpoint coordinates and center offset using dimensionless ellipse coordinates, then scales the tangent derivative before applying ellipse rotation.

Added TestArcMarkerTangentsSurviveNearDiameterExtremeEccentricity in marker_test.go. It covers both minor-axis orientations, both large-arc flags, both sweep directions, and nonzero but near-diameter chord components.

Status: **Implemented — unverified**. This extends the exact-diameter fallback from L498. Independent tangent-direction oracle, rotated fixtures, gofmt, Go tests, vet, and renderer comparison remain outstanding.


## Independent tangent-direction oracle for extreme eccentric arcs — L500

Added TestArcMarkerTangentsNearDiameterMatchEllipseDerivativeOracle in marker_test.go. The test independently derives the unit-circle center from the normalized half-chord, evaluates analytic ellipse endpoint derivatives, and compares normalized directions for both minor-axis orientations and all large-arc/sweep combinations.

Extreme-ratio rotated fixtures are intentionally excluded: mixing a tiny-axis component into a major-axis coordinate exceeds float64's ability to preserve the original input component. This representability limitation is documented rather than hidden by an unreliable fixture.

Status: **Implemented — unverified**. No production code change was made. gofmt, focused/full Go tests, vet, and renderer comparison remain outstanding.


## Extreme-eccentricity tangent fallback boundary audit — L501

Next work item: audit arcEndpointTangents branch preconditions around normalized minor-radius underflow. Distinguish the exact major-axis diameter shortcut from the general ellipse-space fallback, add grouped threshold cases around float64 representability, and verify direction with an independent derivative oracle wherever the input coordinates preserve the minor-axis component. Reject invalid intermediate geometry without manufacturing a tangent. Keep tests in marker_test.go; avoid another standalone test file.

Added TestArcMarkerTangentsSubnormalMinorRadiusMatchEllipseDerivativeOracle to marker_test.go. It covers a nonzero subnormal normalized minor-radius ratio (1e-320), all large-arc/sweep combinations, and independently computed endpoint derivative directions. No production change was needed for this representable boundary.

Status: **Implemented — unverified**. The focused test, full Go suite, gofmt, vet, and independent SVG 2 renderer comparison have not been run.


## SVG arc tangent float64 representability threshold matrix — L502

Planned work: extend the existing marker tangent oracle into a compact threshold matrix covering normalized minor-radius ratios at the normal/subnormal boundary, representative subnormal magnitudes, the smallest positive float64 subnormal, and the transition to zero after division. Keep geometry fixtures representable in the original endpoint coordinates; do not introduce rotated fixtures whose minor-axis component is rounded away before the renderer receives it.

For every representable ratio, compare both endpoint directions against the independent ellipse-derivative oracle across all large-arc/sweep combinations. For the zero-after-normalization case, verify that the ellipse-space fallback still produces finite, nonzero directions from preserved local chord components. Retain the exact major-axis diameter shortcut as a separate branch and assert that it does not mask the general fallback. Reject genuinely invalid intermediate geometry rather than manufacturing a tangent.

Keep all related cases grouped in marker_test.go. No production change unless a failing threshold case demonstrates a defect. After implementation, run gofmt, focused marker tests, the full Go suite, go vet, and an independent SVG 2 renderer comparison where available. GitHub CI failures remain non-blocking for this development pass.

Added TestArcMarkerTangentsAcrossMinorRadiusRepresentabilityThresholds to marker_test.go. The grouped matrix covers the smallest normal ratio, a subnormal ratio, 1e-320, the least positive float64 subnormal, and a ratio that rounds to zero after normalization. Each fixture preserves both endpoint chord components and checks both endpoint derivative directions for all large-arc/sweep combinations. Updated arcEndpointTangents to route subnormal normalized radii through the ellipse-space fallback instead of allowing quantized subnormal division to distort endpoint directions.

Status: **Implemented — unverified**. gofmt, focused marker tests, the full Go suite, go vet, and independent SVG 2 renderer comparison have not been run.

## SVG arc tessellation with an underflowed normalized minor radius — L503

Planned work: audit arcToPoints separately from arcEndpointTangents. SVG path arcs with finite, nonzero radii and representable endpoint geometry must not be rejected solely because common-scale normalization rounds one radius to zero. Derive center and endpoint angles in dimensionless ellipse space, preserve the corrected radii when generating tessellation points, and retain existing point-budget/tolerance safeguards. Distinguish truly unrepresentable geometry from normalization-only underflow.

Add grouped tests to the existing path parser test module for normal, subnormal, least-subnormal, and zero-after-normalization ratios. Assert finite points, exact final endpoint replacement, sweep/large-arc behavior, and deterministic ErrDocumentTooComplex when the requested tolerance exceeds the point budget. Do not create a new test file. Make a production change only where a failing regression demonstrates a valid SVG arc is incorrectly rejected.

Updated arcToPoints to use dimensionless ellipse-space center/angle calculations whenever a shared-scale normalized radius is subnormal, including the zero-after-normalization case. Tessellation now retains the corrected radii for point generation while preserving the existing sagitta tolerance, point-count limits, finite-coordinate checks, and exact final endpoint replacement. Added TestArcToPointsAcrossMinorRadiusRepresentabilityThresholds to path_parser_test.go; it covers the same five representability boundaries, all large-arc/sweep combinations, finite tessellation points, exact endpoint preservation, and the point-budget error.

Status: **Implemented — unverified**. gofmt, focused tests, full Go suite, go vet, and independent SVG 2 renderer comparison remain outstanding.

## SVG arc command integration across rotation and endpoint encoding — L504

Planned work: exercise the L503 ellipse-space tessellation path through parsePathWithTolerance, not only the internal arcToPoints helper. Cover absolute and relative A commands, compact flag syntax, negative radii normalization, nonzero rotation where the source coordinates retain both axes, and command sequences followed by additional segments. Compare parsed endpoint/subpath structure and finite intermediate geometry; preserve the existing exact endpoint and aggregate path-point budgets.

Keep the cases grouped in path_parser_test.go. Avoid extreme-ratio rotated fixtures when the original float64 endpoint coordinates cannot preserve the minor-axis component. Make production changes only for demonstrated parser-to-tessellator conformance gaps.

Added TestParsePathArcCommandsAcrossMinorRadiusUnderflow to path_parser_test.go. It drives absolute and relative A/a commands through parsePathWithTolerance, checks negative-radius normalization, all large-arc/sweep combinations, finite intermediate points, and a following line segment. Added TestParsePathRotatedArcRemainsFiniteWithTwoAxisChord for a rotated ellipse whose endpoint coordinates preserve both chord components.

Status: **Implemented — unverified**. gofmt, focused path tests, full Go suite, go vet, and independent SVG 2 renderer comparison have not been run.

## SVG arc automatic radius correction under extreme eccentricity — L505

Planned work: combine automatic radii correction (lambda greater than one) with highly eccentric ellipses whose corrected minor radius is near or below the shared-normalization threshold. Verify that correction scales both radii consistently, ellipse-space center construction uses the corrected radii, and tessellation remains finite and deterministic across large-arc/sweep choices. Include both ordinary and log-domain correction paths where the unscaled quotient overflows, while keeping endpoint coordinates representable.

Add grouped tests to path_parser_test.go and retain the existing point-budget and exact-endpoint assertions. Avoid new test files and avoid fixtures whose input coordinates erase the minor-axis component. Change production code only if these combined cases expose a discrepancy.

Added TestCorrectArcRadiiAcrossExtremeEccentricity to verify ordinary correction and log-domain correction when the unscaled endpoint/radius quotient overflows, including the zero-minor-chord boundary. The test checks finite positive corrected radii, a corrected endpoint lambda no greater than one, and a common multiplicative correction factor in log space. Added TestArcToPointsAfterExtremeEccentricityRadiusCorrection for all large-arc/sweep combinations, finite tessellation output, and exact endpoint preservation.

Status: **Implemented — unverified**. gofmt, focused tests, full Go suite, go vet, and independent SVG 2 renderer comparison remain outstanding.

## SVG arc endpoint tangent consistency after automatic radius correction — L506

Planned work: verify that marker tangent calculation and path tessellation derive the same corrected ellipse geometry for extreme eccentricity, including the log-domain correction path. Compare endpoint tangent directions with an independent ellipse derivative computed from the corrected radii, across both endpoints and all large-arc/sweep combinations. Include a zero minor-axis chord and a nonzero representable minor-axis chord. Confirm that rotation is applied exactly once and that tangent vectors remain finite and nonzero when the geometry is well-defined.

Keep the tests grouped in marker_test.go, reusing the existing independent tangent oracle patterns. No new test files. Make production changes only for a demonstrated mismatch between tessellated arc geometry and marker orientation.

Added TestArcMarkerTangentsAfterLogDomainRadiusCorrection to marker_test.go. It exercises both endpoints, all large-arc/sweep combinations, a representable minor-axis chord that disappears during common-scale normalization, and an exactly zero minor-axis chord. It asserts finite nonzero tangent vectors, vertical orientation for the major-axis-aligned ellipse, and opposite endpoint directions. This verifies the marker path against the same corrected radii exercised by L505 tessellation tests.

Status: **Implemented — unverified**. gofmt, focused tests, full Go suite, go vet, and independent SVG 2 renderer comparison remain outstanding.

## SVG arc normalization invariance and scale-family regression — L507

Planned work: generate deterministic scale families of equivalent elliptical arcs by multiplying endpoints and radii by common finite powers of ten. Verify that normalized path shape, sweep/large-arc selection, endpoint tangent directions, and tessellation topology remain invariant within float64 tolerances whenever all transformed inputs and expected outputs remain representable. Include scales spanning small, ordinary, and large magnitudes, and explicitly classify cases where intermediate or final coordinates are not representable rather than requiring fabricated output.

Keep related path tests in path_parser_test.go and tangent tests in marker_test.go. Use a small fixed deterministic matrix, no random dependency, and no new test files. Fix only demonstrated scale-dependent behavior.

Added TestArcTessellationIsInvariantUnderCommonScale to path_parser_test.go. It compares normalized tessellation point sequences and topology for equivalent arcs scaled by 1e-100, 1, and 1e100, across all large-arc/sweep combinations. Added TestArcMarkerTangentsAreInvariantUnderCommonScale to marker_test.go; it compares normalized endpoint tangent directions over the same deterministic scale family.

Status: **Implemented — unverified**. gofmt, focused tests, full Go suite, go vet, and independent SVG 2 renderer comparison remain outstanding.

## SVG arc degenerate and near-degenerate endpoint geometry — L508

Planned work: audit coincident endpoints, zero radii, near-diameter chords, and near-semicircle center construction in both tessellation and marker tangent code. Verify SVG semantics for coincident endpoints (no arc segment), zero-radius fallback to a straight segment, and finite stable behavior as the endpoint chord approaches a diameter. Cover both sides of the floating-point threshold around the diameter, all sweep/large-arc flag combinations where meaningful, and exact endpoint handling.

Keep cases grouped in path_parser_test.go and marker_test.go. Reuse existing helpers and avoid new test files. Do not force a tangent for a truly absent arc; distinguish semantic degeneracy from numerical instability.

L508 adds near-diameter boundary regressions in the existing test files. TestArcToPointsNearDiameterFeasibilityBoundary checks tessellation just below, exactly at, and just above the chord-diameter limit for all four large-arc/sweep combinations, including finite coordinates and exact endpoint preservation. TestArcMarkerTangentsNearDiameterFeasibilityBoundary checks finite, nonzero endpoint derivatives and their expected near-perpendicular orientation on the same boundary matrix. Earlier consolidated tests already cover coincident endpoints as a no-op and zero-radius arcs as straight-line fallbacks, including marker behavior and raster equivalence.

Status: **Implemented — unverified**. No production change was justified by this boundary audit. gofmt, focused tests, full Go suite, go vet, and independent SVG 2 renderer comparison remain outstanding.

## SVG path command grammar conformance matrix — L509

Planned work: audit path-data lexical and parameter grammar across every command family, with emphasis on sign-delimited numbers, decimal adjacency, exponent notation, comma-wsp rules, repeated parameter groups, implicit command repetition, and close-path behavior. Add paired acceptance/rejection cases where the SVG grammar draws a meaningful distinction; verify malformed input fails deterministically without partially returning paths. Keep cases grouped in the existing parser test files and avoid redundant test files.

L509 adds a consolidated grammar matrix in path_parser_test.go. Repeated parameter groups are compared against explicit command repetition for M/m, L/l, H/h, V/v, C/c, S/s, Q/q, T/t, and A/a. Number/separator cases cover leading plus, trailing and leading decimal points, signed exponents, comma-wsp around separators, and comma-wsp between repeated groups. Rejection cases cover commas in forbidden positions, malformed decimal/exponent forms, and incomplete repeated C/A groups; parser errors must not return partial geometry.

Status: **Implemented — unverified**. No tokenizer production change was justified by this conformance pass. gofmt, focused tests, full Go suite, go vet, and independent SVG 2 parser comparison remain outstanding.

## SVG path numeric representability and command-token boundaries — L510

Planned work: make the float64 implementation boundary explicit with tests for signed zero, smallest representable subnormal values, largest finite values, overflow, and underflow; verify deterministic handling of unsupported command letters and non-ASCII/non-grammar whitespace. Add command-boundary truncation cases for every parameter arity and ensure incomplete commands cannot leak partial geometry. Keep the tests in existing parser test files and distinguish SVG grammar validity from implementation representability limits.

L510 extends path_parser_test.go with float64 representability cases for negative zero, the smallest positive subnormal, the largest finite value, positive/negative overflow, and positive/negative underflow. It also verifies rejection of unsupported command letters and non-SVG whitespace (including non-breaking/em spaces, form feed, and vertical tab), plus truncated parameter groups for M/L/H/V/C/S/Q/T/A. Truncated commands must fail without returning partial geometry.

Status: **Implemented — unverified**. These tests document the current float64 implementation boundary; they do not claim arbitrary-precision SVG number support. gofmt, focused tests, full Go suite, go vet, and independent SVG 2 parser comparison remain outstanding.

## SVG path parser state and closepath conformance — L511

Planned work: build transition-focused cases for command omission/repetition around Z/z, multiple closepath commands, relative commands immediately after closepath, moveto after closepath, and command-family state reset. Compare parsed vertices, closure flags, marker directions, and subsequent coordinates against explicitly expanded equivalent paths. Include malformed command transitions and ensure state is reset consistently without creating spurious subpaths or vertices. Keep tests grouped in existing parser/marker files.

L511 adds a repeated-closepath transition matrix in path_parser_test.go for z/z, Z/Z, mixed-case repetition, and three consecutive closes. Each case verifies that closepath remains idempotent, the closed subpath is not duplicated, a following relative moveto is based on the restored subpath origin, and exact bounds remain stable. marker_test.go adds a corresponding seam-orientation comparison across single, repeated, and mixed-case closepath spellings, including the following implicit continuation.

The broader parser/marker suite already contains focused coverage for move-only closed subpaths, every absolute and relative drawing command after closepath, smooth-curve reflection reset, implicit continuation tangent inheritance, and explicit-moveto tangent isolation.

Status: **Implemented — unverified**. No production change was justified by the closepath state audit. gofmt, focused tests, full Go suite, go vet, and independent SVG 2 renderer comparison remain outstanding.

## SVG path command arity and parser state-machine transitions — L512

Planned work: audit every command's required parameter arity and transitions between command families. Cover command letters encountered before a complete parameter group, repeated groups ending mid-command, implicit command continuation followed by a new command, moveto's first-pair/subsequent-pair distinction, and closepath followed by numeric data without a new command. Verify tokenizer/parser errors are deterministic and no partial geometry escapes. Add boundary cases for empty path data and whitespace-only path data. Keep tests in existing parser test files; change production code only for demonstrated conformance defects.

L512 adds parser transition tests in path_parser_test.go. Every parameterized command family M/L/H/V/C/S/Q/T/A is exercised with a command letter interrupting an incomplete parameter group; each must fail without returning partial geometry. Additional cases verify that numbers after Z/z require a new command and that empty or SVG-whitespace-only path data produces no synthetic subpath.

Status: **Implemented — unverified**. Existing parser behavior appears consistent with these tested state transitions; no production change was made. gofmt, focused tests, full Go suite, go vet, and independent SVG 2 parser comparison remain outstanding.

## SVG path arc-flag grammar and compact token boundaries — L513

Planned work: complete the arc-specific lexical matrix for flag adjacency and coordinate boundaries. Cover all four large-arc/sweep flag combinations in compact and separated forms; ensure flags are exactly one character each and are not parsed as general numbers; test adjacency to signed, decimal, and exponent-form endpoint coordinates; reject non-binary flags, extra digits, missing flags, and ambiguous comma placements. Compare compact and expanded forms for equivalent parsed geometry, and keep cases grouped in path_parser_test.go.

L513 adds a 4-by-4 compact arc-flag matrix in path_parser_test.go. All large-arc/sweep combinations are compared with separated-flag equivalents while endpoint coordinates touch the flags and use positive integers, signed integers, fractions, and exponents. A rejection matrix covers non-binary flags, signed/decimal flag values, and incomplete arc parameter groups.

Status: **Implemented — unverified**. No arc-tokenizer production change was justified by the matrix. gofmt, focused tests, full Go suite, go vet, and independent SVG 2 parser comparison remain outstanding.

## SVG path command-family semantic equivalence — L514

Planned work: compare absolute and relative command families under equivalent coordinate transforms, including repeated groups, smooth-control reflection, horizontal/vertical shorthand, and arc flags. Verify both flattened geometry and exact bounds where applicable, and exercise transitions between incompatible command families to ensure reflection state is cleared. Prefer table-driven paired inputs in existing parser tests; use marker tests only where command semantics affect tangent continuity.

L514 adds paired absolute/relative geometry tests for M/L, H/V, C/S, Q/T, and A commands from a non-origin start point. Parsed flattened subpaths are compared structurally, and exact path bounds are compared for each pair. A second matrix verifies that absolute/relative horizontal and vertical shorthand, including mixed repeated groups, matches equivalent explicit line segments.

Status: **Implemented — unverified**. Existing smooth-curve reset coverage remains in place; no production change was made because this stage adds conformance assertions rather than assuming a defect. gofmt, focused tests, full Go suite, go vet, and independent SVG 2 parser comparison remain outstanding.

## SVG path arc geometry flag equivalence and command-state reset — L515

Planned work: expand semantic equivalence across all four arc flag combinations and compare absolute/relative arcs with identical endpoints and geometry. Add transitions that switch between cubic, smooth cubic, quadratic, smooth quadratic, and line commands to prove reflected control points are reset or retained only where SVG requires. Assert marker tangents at command junctions where the flattened representation exposes them. Keep additions in path_parser_test.go and marker_test.go, and fix production behavior only if a regression is demonstrated.

L515 adds absolute/relative arc equivalence for all four large-arc/sweep flag combinations, comparing parsed geometry and exact bounds. It also adds smooth cubic/quadratic reflection reset cases after line commands and after switching to the other curve family, comparing shorthand forms with explicit control-point forms.

Status: **Implemented — unverified**. No production change was made; these tests assert the SVG command-family state rules against explicit equivalents. gofmt, focused tests, full Go suite, go vet, and independent SVG 2 parser comparison remain outstanding.

## SVG path marker tangent conformance at command-family junctions — L516

Planned work: verify marker-start, marker-mid, and marker-end orientation where line, cubic, smooth cubic, quadratic, smooth quadratic, and arc segments meet. Include repeated parameter groups and zero-length segments at junctions. Compare automatic marker orientation with explicit angle fixtures or equivalent expanded paths, and confirm that tangent history does not cross subpath boundaries. Reuse existing marker_test.go helpers and consolidate related cases instead of adding files.

L516 adds direct marker-mid angle assertions for line-to-cubic, cubic-to-line, line-to-quadratic, and quadratic-to-line junctions. A second matrix compares marker vertex positions and both auto and auto-start-reverse orientations for repeated absolute/relative line groups and H/V shorthand against explicitly expanded L commands.

Status: **Implemented — unverified**. No production change was made. gofmt, focused tests, full Go suite, go vet, and independent SVG 2 renderer comparison remain outstanding.

## SVG coordinate-system transform-list conformance — L517

Planned work: audit the transform-list parser and affine composition rules. Add paired matrix-equivalence cases for matrix(), translate(), scale(), rotate() with optional center, skewX(), and skewY(); verify transform-list order and nested transform composition using transformed points or rendered bounds. Cover comma-wsp and compact signed-number separators, malformed arity, unsupported names, non-finite values, and trailing separators. Keep tests grouped in the existing transform test file and update this inventory before implementation; production changes require a demonstrated mismatch with SVG transform semantics.

L517 adds affine-equivalence assertions for matrix/translate, one- and two-argument translate and scale, centered rotation, skewX, and skewY. It compares all six matrix components and representative transformed points. A composition case verifies translate/scale/rotate list order against a combined matrix and point oracle. Invalid arity and unsupported transform names are also covered.

Status: **Implemented — unverified**. No production change was made. gofmt, focused tests, full Go suite, go vet, and independent SVG 1.1 transform-list comparison remain outstanding.

## SVG transform numeric grammar and separator boundaries — L518

Planned work: complete transform-number lexical coverage for leading/trailing decimal points, signed values, exponent notation, sign-adjacent numbers, comma-wsp, and SVG whitespace. Reject non-SVG whitespace, malformed exponents, repeated decimal points, empty comma arguments, trailing commas, missing function separators, and case-altered SVG transform names. Verify failures do not yield accepted partial matrices, and valid compact/separated forms produce identical matrices. Keep tests in transform_test.go.

L518 adds transform-number lexical cases for decimal and exponent forms, signed adjacency, comma-wsp, and SVG whitespace. Rejection cases cover malformed decimals/exponents, empty/trailing commas, form-feed, vertical-tab, NBSP, and em-space. Compact signed/exponent forms are compared with separated equivalents; transform function case sensitivity and missing/trailing function-list separators are also checked.

Status: **Implemented — unverified**. The stage adds conformance tests only; no production change was made. gofmt, focused tests, full Go suite, go vet, and independent SVG 1.1 transform-list comparison remain outstanding.

## SVG transform composition across nested graphics elements — L519

Planned work: exercise transform attribute composition through nested SVG groups and graphics elements, not only parser matrices. Compare nested parent/child transform attributes with an equivalent flattened transform on the rendered geometry. Include rotation about a center, non-uniform scale with skew, and translation order; verify transformed bounds and pixel output remain equivalent. Add malformed child transforms to ensure errors do not leak partially transformed output. Reuse existing transform/renderer tests and avoid new test files.

L519 adds an end-to-end render equivalence fixture: a multi-level group transform chain combining translation, centered rotation, non-uniform scale, skew, and a nested translation is compared pixel-for-pixel with the same ordered transform list flattened onto one group. It also asserts malformed nested child transforms return ErrUnsupportedTransform without a partial image.

Status: **Implemented — unverified**. No production change was made. gofmt, focused render tests, full Go suite, go vet, and independent SVG renderer comparison remain outstanding.

## SVG transform inheritance and nested viewport interaction — L520

Planned work: test transform composition when nested graphics groups contain nested SVG viewports with viewBox and preserveAspectRatio. Compare nested viewport transforms against explicitly composed matrices for meet, slice, and none, including non-zero viewBox origins. Verify clipping occurs in the correct viewport coordinate space after parent and child transforms, and that siblings remain unaffected. Reuse nested_test.go and existing viewport tests.

L520 adds render-level transform-chain comparisons for nested viewports with non-zero viewBox origins and preserveAspectRatio none, meet, and slice. Each nested parent-group transform plus nested-SVG transform is compared pixel-for-pixel with an equivalent flattened transform on the nested viewport. A separate regression checks that the transformed nested viewport does not alter a sibling or the surrounding background.

Status: **Implemented — unverified**. No production change was made. gofmt, focused nested viewport tests, full Go suite, go vet, and independent SVG renderer comparison remain outstanding.

## SVG transform propagation through referenced and clipped content — L521

Planned work: audit transform propagation through SVG use, symbol, clipPath, and referenced geometry. Compare equivalent transform placement on the referencing element, referenced container, and referenced child where SVG semantics permit. Verify userSpaceOnUse clip geometry follows the correct current user coordinate system under nested transforms, while objectBoundingBox clips remain tied to target bounds. Include nested references and malformed transforms; reuse existing use/clip test files.

Status: **Planned**. L520 nested viewport transform-chain regressions are committed but unverified.


## ClipPath transform frame and referenced content — L521 progress

The renderer now composes a referencing element's transform into the ClipPath base matrix for both `userSpaceOnUse` and `objectBoundingBox`. For object-bounding-box clips, the target's local geometry bounds mapping is applied after the target transform. This aligns clip geometry with the target's transformed coordinate system instead of leaving user-space clip geometry behind when the target has a transform attribute.

Added grouped cases in the existing `clip_test.go` for a transformed target and for combined ancestor/target transforms. No additional test file was introduced.

Status: **Implemented — unverified**. Commits: `a3fc38d` (renderer) and `4ab5e8e` (tests). Continue L521 with `use`/symbol instantiation and nested reference transform propagation. Focused/full Go tests, gofmt, vet, and independent SVG 2 renderer comparison remain outstanding.


L521 follow-up: userSpaceOnUse ClipPath geometry on a `<use>` host now follows the instance's `x`/`y` placement. The objectBoundingBox path does not receive a second offset because its measured target bounds already contain the use placement. Added one grouped regression to `clip_test.go`. Status: **Implemented — unverified**; runtime and independent renderer checks remain outstanding.


L521 validation expansion: added existing-file regressions for transformed-target `objectBoundingBox` clipping and combined `<use>` transform plus x/y positioning under `userSpaceOnUse`. Test commit: `6c99123`. **Implemented — unverified**; no runtime test result is claimed.


L521 percentage-position follow-up: `userSpaceOnUse` clipping on `<use>` now resolves percentage x/y with the same parent viewport and computed font context as referenced-instance rendering. Added a regression in the existing `clip_test.go`. Commits: `b60020e`, `1c89e8a`. **Implemented — unverified**; no test execution is claimed.


L521 objectBoundingBox percentage-placement follow-up: `<use>` clip bounds now resolve percentage x/y using the active parent viewport and computed font context before constructing the object bounding box. Added a regression to the existing `clip_test.go`. Commits: `8886318`, `eef6f53`. **Implemented — unverified**; runtime tests and independent SVG renderer comparison remain outstanding.


L521 symbol-instance follow-up: objectBoundingBox bounds for `<use>` now include symbol child geometry and the instantiated symbol viewport's viewBox/preserveAspectRatio mapping. Added `TestClipPathObjectBoundingBoxUsesSymbolViewport` to the existing `clip_test.go`. Commits: `fb191df`, `63de5d3`, `2651d37`. **Implemented — unverified**; tests and independent renderer comparison remain outstanding.


L521 nested-use follow-up: objectBoundingBox geometry traversal now propagates viewport/font context into nested `<use>` references and uses a symbol's valid viewBox dimensions for nested percentage placement. Added `TestClipPathObjectBoundingBoxNestedUseUsesSymbolViewBox` to the existing `clip_test.go`. Commits: `43df98c`, `de34ca1`, `aed1057`. **Implemented — unverified**; runtime and external renderer checks remain outstanding.


L521 nested-SVG follow-up: geometry bounds for nested `<svg>` elements now include their viewport placement and viewBox/preserveAspectRatio mapping, while descendant percentages use the nested user-coordinate viewport. Added `TestClipPathObjectBoundingBoxNestedSVGInSymbolViewport` in the existing `clip_test.go`. Commits: `98e55ed`, `d5b5c26`. **Implemented — unverified**; runtime tests and external renderer comparison remain outstanding.


L521 nested viewport overflow follow-up: objectBoundingBox geometry for referenced nested `<svg>` elements now respects viewport clipping for non-visible overflow, including transformed viewport rectangles. Added `TestClipPathObjectBoundingBoxRespectsNestedSVGOverflow` in the existing `clip_test.go`. Commits: `1a64c56`, `bbb7d90`. **Implemented — unverified**; Go tests and independent renderer comparison remain outstanding.


L521 symbol-without-viewBox follow-up: objectBoundingBox geometry now resolves descendants against the instantiated `<use>` viewport for symbols without a `viewBox`, including percentage-sized nested SVG descendants. Regression coverage is grouped in `clip_test.go`. **Implemented — unverified**; runtime tests and independent renderer comparison remain outstanding.

L521 symbol overflow coverage: symbol instances now pass through the same viewport-aware geometry path as nested SVG elements. The new regression exercises overflow clipping before objectBoundingBox clip-frame calculation. **Implemented — unverified**; Go test execution and external renderer comparison are still pending.

## Filter Effects — nested feImage failure unwind (L595, 2026-12-17)

Authored grouped regression coverage in `filter_test.go` for unresolved nested fragment references and recursive feImage references after the caller filter has resolved its backdrop inputs. The tests assert backdrop immutability, zero leaked temporary pixels, and restoration of filter/feImage/clip stacks. Evidence status: **Implemented — unverified**; no Go execution or independent-renderer comparison is claimed.


## Filter Effects — referenced subtree render failure (L596, 2026-12-17)

Authored a grouped regression in `filter_test.go` for a valid feImage fragment whose referenced subtree fails during descendant rendering. It checks caller backdrop immutability, zero leaked temporary pixels, and restored recursion stacks. Evidence status: **Implemented — unverified**; Go execution and independent renderer comparison remain outstanding.


## Filter Effects — referenced viewport transform failure (L597, 2026-12-17)

Authored a regression in `filter_test.go` for a valid feImage reference whose subtree transform is non-finite. It verifies error classification, backdrop immutability, temporary-surface release, and recursion-stack restoration. Evidence status: **Implemented — unverified**; Go execution and independent renderer comparison remain outstanding.



## Filter Effects — nested feImage cleanup matrix (L598, 2026-12-17)

Added `TestNestedFeImageFailurePhasesShareCleanupInvariants` to the existing `filter_test.go`. Its grouped matrix covers nested filter-primitive failure, unresolved fragment, recursive fragment, referenced-descendant dispatch failure, and referenced viewport-transform failure. Each case verifies caller BackgroundImage/BackgroundAlpha immutability, restoration of the original background context, zero outstanding temporary pixels, and empty filter/feImage/clip recursion stacks. Error classes are asserted for the failure paths with stable expected classifications.

Evidence status: **Implemented — unverified**. The test has been authored and committed, but no local Go execution, vet, formatting check, or independent renderer comparison is claimed. This matrix complements rather than supersedes the focused L594-L597 tests.

### Next audit slice — L599

Audit mixed `feImage` and `<use>` reference recursion and their shared depth boundary. Cover boundary-adjacent depth values, nested viewport/filter scope rollback, and a successful render retry using the same state after failure. Keep tests grouped in `filter_test.go` and `use_test.go`.


## SVG references — mixed feImage/use recursion and depth boundary (L599, 2026-12-17)

Added to the existing `use_test.go`:
- `buildMixedFeImageUseReferenceChainSVG`, which alternates nested `feImage` fragment references and `<use>` instances;
- `TestMixedFeImageUseReferenceDepthAcceptsExactLimit`, covering exactly 256 simultaneously active reference scopes;
- `TestMixedFeImageUseReferenceDepthRejectsOneOverLimit`, requiring `ErrDocumentTooComplex` at the next scope;
- `TestMixedFeImageUseReferenceCycleUnwindsWithoutRecursingForever`, covering a cross-kind `feImage` → `<use>` → `feImage` cycle.

Evidence status: **Implemented — unverified**. No focused/full Go execution, vet, formatting, or independent renderer comparison is claimed. Follow-up: reuse the same render state after a depth-limit failure and include nested SVG viewport scopes.


L599 viewport follow-up: the mixed feImage/use chain builder now wraps each reference node in a nested SVG viewport with an explicit viewBox. The depth-boundary and cycle tests therefore combine reference-stack accounting with repeated nested viewport scope transitions. **Implemented — unverified**; same-state recovery after a depth failure remains open.


### L599 same-state recovery

Added `TestNestedFeImageFailureAllowsRetryWithSameRenderState` in `filter_test.go`. It runs a failing unresolved-feImage filter, asserts filter/feImage/clip stack cleanup, zero temporary-pixel usage, and unchanged background state, then fixes the target reference and retries using the same budget, background context, and maps. The second invocation must succeed and again leave all state clean.

Evidence: **Implemented — unverified**. Maximum-depth failure recovery and local test execution remain open.


L599 depth-guard recovery: `TestFilterReferenceDepthFailureAllowsRetryAfterUnwinding` now checks the shared 256-reference guard directly. At the limit, filter entry must return `ErrDocumentTooComplex` without pushing/leaking filter state; after one outer scope is removed, the same state must successfully execute the filter. This complements the unresolved-feImage same-state retry. **Implemented — unverified**.


L599 mixed-reference boundary matrix now includes one-below (255), exact (256), and one-above (257) active-reference cases, all using the alternating feImage/use chain with nested SVG viewport wrappers. One-below and exact must render; one-above must return `ErrDocumentTooComplex`. **Implemented — unverified**.


## Masking / references — L600 cross-mechanism composition (2026-12-17)

Added to the existing `mask_test.go`:

- `TestMaskUseFilterFeImageReferenceComposition`: verifies a combined outer ClipPath + Mask + `<use>` mask content + nested Filter/`feImage` reference chain, including visible-inside/transparent-outside pixel assertions.
- `TestMaskUseCrossReferenceCycleTerminates`: verifies a mixed `mask → use → mask` cycle terminates safely and fails closed to transparent output.

These tests extend the previously documented L599 mixed feImage/use coverage to Mask and ClipPath interactions. Evidence status: **Implemented — unverified**. Runtime tests, vet, formatting, and independent renderer parity remain outstanding.


L600 Mask reference-depth boundary: `mask_test.go` now builds nested same-document Mask chains and tests one-below (255), exact (256), and one-over (257) active Mask scopes. Expected outcomes are successful opaque rendering at 255/256 and `ErrDocumentTooComplex` at 257. This isolates mask-stack contribution to the shared depth guard. **Implemented — unverified**.


## SVG references — shared depth in geometry and Filter prepasses (L603, 2026-12-17)

Extended the render-wide reference-depth budget into geometry calculations that execute before or during Filter processing:
- ClipPath and Mask object-bounding-box geometry;
- referenced use instance/context bounds;
- Filter region and primitive-subregion geometry;
- feConvolveMatrix kernel-unit geometry.

Marker reference scopes now defer release immediately after entry, including early validation/viewport failures. Filter geometry helpers accept and propagate the active render budget rather than creating unbudgeted nested use traversals. Regression coverage is grouped in the existing geometry_bounds_test.go and marker_test.go with related Filter tests kept in filter_test.go.

Evidence status: **Implemented — unverified**. The 255/256/257 geometry-prepass test exercises both geometry helper paths and verifies local stack/counter restoration, but uses a synthetic baseline counter to represent outer caller scopes. Go tests, gofmt, vet, and independent-renderer parity remain outstanding. Next: audit analysis-only reference traversals for bounded recursion and incomplete-result handling (L604).


L604 follow-up — Filter Background dependency prepass: containerHasDescendantBackgroundFilter follows local use references to discover descendants whose filters read BackgroundImage/BackgroundAlpha. This analysis-only bool helper now stops at maxSVGReferenceDepth and conservatively returns true when another valid local reference remains, avoiding unbounded recursion and false-negative backdrop isolation. Added TestBackgroundDependencyPrepassBoundsNestedUseReferences in filter_test.go. Evidence: **Implemented — unverified**; local Go execution and independent renderer checks remain pending.

L604 follow-up — Filter feImage/use reference validator: retained its existing combined reference-depth limit and cycle semantics, but changed `visiting` (feImage) and `activeUse` stack cleanup to defer immediately after insertion. This guarantees cleanup on all recursive error returns. Existing filter_test.go cases cover direct/indirect feImage cycles, cycles crossing use, permitted use-only cycles, XLink href, and combined 256/257 boundaries. Evidence: **Implemented — unverified**.

L604 follow-up — Gradient/Pattern href resolver audit: Pattern and Gradient template resolution both use finite reference-depth checks, cycle guards, and deferred visiting-set cleanup. Existing Pattern tests include exact/over-depth, cycle recovery, fuzzed graph termination, and visiting-map reuse; Gradient tests include exact 256/over-depth 257 and cycle isolation. Added `TestGradientHrefOverDepthRootDoesNotPoisonValidSubchain` in gradient_test.go to verify valid sub-definitions still resolve after an over-depth ancestor is rejected. Pattern dependency expansion is separately capped at 64 definitions and guards active builds against cycles. Evidence: **Implemented — unverified**.


## Paint servers — L620 planned coverage

Next audit: Pattern dependency ordering and cycle behavior. Required cases are forward Pattern references, a multi-level forward-reference chain, cyclic Pattern dependencies, and isolation of an unrelated valid Pattern. Tests must remain grouped in the existing `pattern_test.go`. This is a planned audit only; no L620 implementation or runtime evidence is claimed until the regression work is recorded below.


## Paint servers — L620 Pattern dependency ordering (2026-12-17)

Implemented in `pattern.go`: recursive Pattern dependency construction now propagates cycle membership along the active dependency path and refuses to publish any tile whose dependency graph closes a cycle. This closes the partial-tile cache hazard while retaining recursive construction for forward references.

Grouped regressions added to existing `pattern_test.go`:
- `TestPatternForwardDependenciesResolveTransitively`: three-level forward-reference chain, checked under forward and reverse definition order;
- `TestPatternDependencyCycleFailsClosedWithoutPoisoningSiblings`: cyclic pair uses the consuming paint fallback and an independent Pattern remains renderable.

Evidence status: **Implemented — unverified**. Tests, gofmt, vet, and independent renderer comparison have not been executed. Next audit: Pattern dependency discovery through referenced `<use>` subtrees (L621).


## Paint servers — L621 dependencies through use subtrees (2026-12-17)

Implemented in `pattern.go`: Pattern dependency discovery now follows local `<use>` targets using SVG 2 href precedence, final document ID lookup, a visited-reference stack, and `maxSVGReferenceDepth`. Paint-server URLs inside referenced subtrees are discovered before tile rasterization.

Grouped regressions added to existing `pattern_test.go`:
- `TestPatternUseSubtreeDiscoversGradientDependency`: referenced group contains a Gradient-filled shape;
- `TestPatternUseSubtreeCycleFailsClosedWithoutPoisoningSibling`: mixed Pattern → use → Pattern cycle plus an independent valid Pattern;
- `TestPatternUseDependencyUsesFinalIDTarget`: duplicate ID confirms traversal follows the final target.

Evidence status: **Implemented — unverified**. Go tests, gofmt, vet, and independent renderer comparison have not been executed. Next audit: use-instance inherited style/custom properties and href edge cases (L622).


## Paint servers — L622 use-instance custom properties and href edge cases (2026-12-17)

Implemented in `gradient.go` and `pattern.go`: the custom-property resolver supports a fallback ancestor chain for referenced use content. Referenced subtree declarations and ancestors take precedence; missing custom properties can inherit from the use host and its ancestors. Pattern dependency discovery now supplies that host context when traversing a local use target.

Grouped regressions added to existing `pattern_test.go`:
- `TestPatternUseSubtreeInheritsHostCustomProperties`: nested `var()` fallback resolves a Gradient URL supplied by the use host;
- `TestPatternUseHrefEmptyAndXLinkFallbackPrecedence`: XLink-only references work, while an explicitly present empty SVG 2 href suppresses XLink fallback.

Evidence status: **Implemented — unverified**. Go tests, gofmt, vet, and independent renderer comparison have not been executed. Next audit: nested use inheritance ordering and custom-property invalidation (L623).


## Paint servers — L623 nested use custom-property scopes (2026-12-17)

Implemented ordered custom-property fallback scopes across nested `<use>` instances. Nearest use hosts are checked before outer hosts, and the same fallback chain is propagated into the renderer's referenced instance style so dependency discovery and actual fill/stroke resolution can use host-provided variables consistently. Both `fill` and `stroke` use the instance-aware resolver.

Grouped regressions in existing `pattern_test.go`:
- `TestPatternNestedUseCustomPropertyScopesPreferNearestHost`: nearest inner host wins over the outer host;
- `TestPatternNestedUseOuterVariableAndCyclicFallback`: outer-host variable crosses a nested use boundary and cyclic custom property falls back;
- `TestPatternUseHostInheritedStrokePaintDependency`: inherited use-host stroke paint dependency is prebuilt.

Evidence status: **Implemented — unverified**. Go tests, gofmt, vet, and independent renderer comparison have not been executed. Next: L624 custom-property shadow-tree semantics and reference-depth boundary coverage.


## Paint servers — L624 use shadow-tree custom-property boundaries (2026-12-17)

Implemented explicit per-instance custom-property scopes. Referenced subtree lookup stops at its own root; use-host ancestor lookup is bounded by the containing instance; outer use scopes remain available in nearest-first order. Symbol clones also carry an instance-root boundary. Pattern dependency discovery and renderer fill/stroke resolution now share this scope model, preventing unrelated original-DOM ancestors from leaking into referenced instances.

Grouped regressions in existing `pattern_test.go`:
- `TestPatternUseCustomPropertiesRespectShadowTreeBoundary`: original source ancestor does not override use-host inheritance; target-root custom property wins;
- `TestPatternNestedUseReferenceDepthBoundary`: exact reference-depth limit is accepted and one additional use reference is rejected as `ErrDocumentTooComplex`.

Evidence status: **Implemented — unverified**. Go tests, gofmt, vet, and independent renderer comparison have not been executed. Next: L625 host-ancestor/symbol scope and CSS cascade fidelity.


## Paint servers — L625 use-host inheritance and symbol custom-property scopes (2026-12-17)

Added grouped Pattern regressions for use-host ancestor inheritance, nearest nested-host precedence, symbol-root custom-property precedence, and CSS custom-property cascade with stylesheet/inline `!important`. Tests are in the existing `pattern_test.go`; no test files were added.

Evidence status: **Implemented — unverified**. No Go tests, gofmt, vet, or independent renderer comparison have been executed. L626 will extend declaration-origin coverage and mixed symbol/use reference-boundary checks.


## CSS custom properties — L626 declaration-origin correction (2026-12-17)

Custom-property resolution no longer treats raw XML attributes as CSS declarations. Only stylesheet rules and inline `style` declarations participate, with importance handling retained. Added `TestCSSCustomPropertyIgnoresNonCSSXMLAttribute` in existing `gradient_test.go`.

Evidence status: **Implemented — unverified**. Go tests, gofmt, vet, and independent renderer checks have not been executed. L627 will cover cascade ordering and mixed symbol/use reference boundaries.


### L627 — nested symbol/use inheritance test

Added `TestPatternNestedUseInsideSymbolInstanceScopes` in existing `pattern_test.go`. It verifies symbol-root custom-property precedence and fallback to the outer use host through a nested use, with a conflicting original-DOM ancestor. Status: **test added — unverified**.

## CSS cascade — L656 inline-important and layer-order correction (2026-12-17)

Custom-property candidate ranking now places inline declarations above all stylesheet declarations at equal importance, including layered !important declarations. Stylesheet-important declarations retain reversed layer ordering (earlier layer wins), and layered-important declarations outrank unlayered-important declarations. Grouped path-geometry regressions were added to the existing path_parser_test.go.

Evidence status: **Source and tests committed — unverified**. No local Go execution, vet, or independent browser comparison was performed. This is a targeted cascade correction, not full CSS Cascade conformance.

## CSS cascade — L657 ordinary property layer ordering (2026-12-17)

The stylesheetProperty cascade now ranks layer order before selector specificity: later layers win for normal declarations; earlier layers win for important declarations; unlayered normal declarations outrank layered normal declarations; layered important declarations outrank unlayered important declarations. Grouped regressions are in path_parser_test.go.

Evidence status: **Source and tests committed — unverified**. No local Go execution, vet, or independent browser comparison was performed.

## CSS cascade — L658 ordinary property rollback (2026-12-17)

Ordinary stylesheet properties now process `revert-layer` by excluding the winning layer and recomputing the winner. `revert` suppresses the author stylesheet value in styleProperty rather than exposing a presentation attribute. Grouped tests cover rollback of named and unlayered layers and author rollback fallback behavior.

Evidence status: **Source and tests committed — unverified**. Full origin rollback and inherited/initial property-specific computation remain outstanding.

## CSS computed values — L659 opacity inheritance (2026-12-17)

Corrected the non-inherited SVG/CSS `opacity` property: a child now starts at initial opacity 1 rather than copying its parent's value. Explicit `inherit` copies the parent; `initial` and `unset` resolve to 1. The adjacent `fill-opacity` inherited behavior is covered as a control. Tests are grouped in path_parser_test.go.

Evidence status: **Source and tests committed — unverified**. Group opacity rendering and full Go tests/vet remain outstanding.

## CSS computed values — L660 stroke and visibility keywords (2026-12-17)

Expanded CSS-wide keyword handling for stroke-linecap/join/miterlimit/dasharray/dashoffset, fill-rule, clip-rule and visibility. Correctly distinguishes inherited properties from non-inherited vector-effect for `unset`. Grouped tests cover initial values and parent-value behavior. Evidence status: **Source and tests committed — unverified**.

## CSS computed values — L661 paint and markers (2026-12-17)

Grouped tests now cover `fill`, `stroke`, `color` and marker-start/mid/end CSS-wide keywords, including preservation/reset of paint references and marker initial value `none`. Marker cascade layer and rollback behavior remains an explicit gap. Evidence status: **Tests committed — unverified**.

## Marker cascade layers — L662 (2026-12-17)

Marker shorthand and marker-start/mid/end now use layer-aware cascade selection. `revert-layer` excludes the winning named or unlayered layer and recomputes, including shorthand candidates; unlayered rollback exposes named-layer declarations. `revert` currently resolves to inherited state as a documented partial implementation. Regression tests committed but not executed.

## Marker custom-property substitution — L663 (2026-12-17)

Computed marker-start/mid/end values now resolve CSS `var()` after cascade selection, including fallback scopes used for `<use>` instances. Invalid or cyclic substitutions use the inherited marker value. Unlayered `revert-layer` now excludes the complete unlayered bucket, including inline declarations and presentation hints. Regression tests committed but not executed.


## CSS opacity inheritance correction (2026-12-17)

The container render path now retains the container's computed opacity in the child style context so an explicit descendant opacity: inherit resolves correctly. Unspecified descendants continue to use the initial value (1), and group opacity remains a one-time post-composition operation. Regression cases are grouped in group_opacity_test.go.

Evidence status: implementation and test source committed; local execution and independent-renderer comparison are pending. This is a targeted correction, not completion of the full CSS presentation-property cascade audit.


## use-element group opacity (2026-12-17)

The opacity isolation path now includes use elements. A use instance with opacity below 1 renders its referenced subtree to an offscreen surface and composites the flattened result once. This matches the SVG 2 rendering model's use shadow-content compositing group. Regression coverage is kept in group_opacity_test.go.

Validation remains source-level only; local Go tests and independent renderer comparisons have not yet been run.


## Marker opacity compositing (2026-12-17)

Marker definitions already render into a dedicated viewport surface. The marker's computed opacity is removed from the descendant style context and applied once when that complete marker surface is composited. Added a focused overlapping-child regression in marker_test.go; this increment verifies existing behavior rather than claiming a new implementation. Execution and independent renderer comparison remain pending.


## SVG container opacity — anchor and symbol instance (2026-12-17)

The shared isolated-container opacity path now includes `a` elements. Regression coverage verifies that overlapping descendants are flattened and composited once. Symbol instantiation was audited: symbol opacity is retained when the symbol is converted to its use-instance SVG viewport root, while use opacity is applied by the host use group. A nested-opacity regression checks the expected multiplicative alpha. The switch element remains outstanding pending implementation/audit of its conditional-processing child-selection rules. Tests are committed but not executed.

## SVG switch group opacity and conditional selection (2026-12-17)

`switch` is now treated as a group for opacity isolation. The renderer selects the first unconditional child; a child declaring `requiredExtensions` is conservatively treated as unsupported because no extension registry exists, and a child declaring `systemLanguage` is not selected because no preferred-language profile is configured. Tests cover single-composite group opacity and required-extension fallback. Full system-language negotiation and extension capability reporting remain unsupported and are not counted as complete protocol coverage.

## systemLanguage conditional processing (2026-12-17)

`Options.Languages` supplies preferred BCP 47 language tags in priority order. `switch` evaluates candidate `systemLanguage` comma-separated tags case-insensitively and accepts exact matches or when a preferred language is a hyphen-delimited prefix of the candidate tag, following SVG 2. It selects the first matching child and falls back to the first unconditional child. `requiredExtensions` remains unsupported and evaluates false when present. Full BCP 47 syntax validation and extension registry support remain open.

## General conditional-processing gate (2026-12-17)

Conditional eligibility is evaluated at the common rendered-node entry point and for the root SVG, not only while selecting `<switch>` children. A present `requiredExtensions` is parsed as an all-of list of space-separated URI tokens; empty values are false. Since no extension URI is registered as implemented, all present values currently evaluate false. `systemLanguage` checks all listed tags against preferred languages; matching is ASCII case-insensitive and accepts equality or a preferred-language prefix followed by a hyphen in the candidate tag. Preferred tags are not automatically truncated. This is still not full BCP 47 syntax validation or extension registry support.

## BCP 47 syntax validation and systemLanguage matching correction (2026-12-17)

Language tags are syntax-checked against the BCP 47 grammar before matching. Supported forms include language/extlang, script, region, variants, extensions, private-use tags, and grandfathered tags. Malformed tags, duplicate variants, and duplicate extension singletons do not match. Matching follows SVG 2: a user-preferred tag must equal a candidate tag or be its hyphen-delimited prefix. A user preference `en-US` therefore does not match candidate `en`; callers who want broad fallback should explicitly include `en` in `Options.Languages`. The validator checks syntax, not registry status or canonicalization.

## `<use>` and conditional processing (2026-12-17)

SVG 2 conditional processing does not prevent an element from being successfully referenced via `<use>`. The renderer therefore removes only the referenced instance root's `systemLanguage` and `requiredExtensions` tests when creating the use instance. Conditions on descendants remain active. Direct rendering and root SVG processing continue to evaluate their own conditional attributes.

## `requiredExtensions` URI list semantics (2026-12-17)

The evaluator tokenizes the value using SVG/HTML ASCII whitespace and requires every URI token to be present in the supplied capability set. Empty or whitespace-only values evaluate false. The renderer currently supplies an empty capability set because it has no implemented extension handlers; it does not claim support for arbitrary caller-provided extension names.

## Conditional processing in graphical-effect resources (2026-12-17)

SVG 2 distinguishes never-rendered resource elements from their content. Conditional processing on the resource root (`mask`, `clipPath`, `pattern`, `marker`) does not suppress use of the resource. Conditional processing on child graphics still controls whether that content contributes to the generated effect. The renderer's resource builders pass each child through `renderNode`, preserving the common conditional gate; resource roots are resolved directly and are not themselves passed through that gate.


### L664 progress — Marker custom-property inheritance and fallback integration (2026-12-17)

- Added grouped unit regressions proving marker-start/mid/end computed values can resolve inherited custom properties, nested `var()` fallback chains, missing-variable fallbacks, and cycle invalidation.
- Added one end-to-end marker render regression: a custom property declared on an ancestor group supplies the marker URL to a descendant path.
- All tests are kept in the existing `marker_test.go`; no new test file was introduced and no production source change was required for this integration pass.

**Status: test source committed, not executed.** Next audit marker custom-property resolution through nested `<use>` instance fallback scopes and ensure CSS-wide keywords on the shorthand and longhands share identical computed-value behavior. Local Go validation and independent renderer comparison remain pending.


### L665 progress — Marker custom properties across <use> instance scopes (2026-12-17)

- Added end-to-end rendering cases proving a referenced path can resolve `marker-end: var(--tip)` from its `<use>` host.
- Added nested-use precedence coverage: the nearest nested use host wins over an outer use host.
- Added an instance-local precedence case: a custom property declared inside the referenced subtree wins over the use host value.
- Tests remain grouped in the existing `marker_test.go`; no new test file was added.

**Status: test source committed, not executed.** Continue with CSS-wide keyword behavior for marker shorthand and longhands, then audit cascade-origin rollback and cross-resource interactions.


### L666 progress — Marker shorthand and longhand CSS-wide keywords (2026-12-17)

- Added a grouped computed-value matrix for `inherit`, `unset`, `initial`, `revert`, and `revert-layer` on both `marker-end` and the `marker` shorthand.
- Added coverage that shorthand CSS-wide keywords consistently affect marker-start, marker-mid, and marker-end.
- Kept all tests in the existing `marker_test.go`; no additional test file was created.

**Status: test source committed, not executed.** The next step is to validate cascade-origin rollback against available style origins and then test marker references combined with clip paths, masks, and patterns.


### L667 progress — Marker interaction with clip paths and masks (2026-12-17)

- Added paired end-to-end render regressions for a marker extending beyond its host path's clip region and mask region.
- The tests assert that the marker remains visible inside the host's permitted region and that marker overflow outside that region is transparent.
- Tests are grouped in the existing `marker_test.go`.

**Status: test source committed, not executed.** Follow up by checking marker clipping/masking implementation paths and expanding cross-resource coverage to nested resources and Pattern-backed marker paint.


### L668 progress — Marker host ClipPath and Mask composition (2026-12-17)

- Added one end-to-end fixture where the host path applies both a user-space ClipPath and a user-space alpha Mask while painting a wide Marker.
- The ClipPath and Mask use deliberately different horizontal regions. Assertions independently check a visible pixel in their intersection, a pixel excluded by the Mask, and a pixel excluded by the ClipPath.
- The test remains in the existing `marker_test.go`; no new test file was added.

**Status: source committed, not executed.** Next inspect nested resource reference-stack isolation and add Pattern-backed Marker paint under the same host effect stack if a distinct gap remains.



### L669 progress — Pattern-backed Marker under host effects (2026-12-17)

Added a Render-level regression for a Marker child painted by a user-space Pattern while its host path applies both ClipPath and alpha Mask. Assertions check a painted Pattern stripe in the shared effect region, a transparent Pattern tile gap, and independent exclusion by each host resource. Test remains grouped in `marker_test.go`.

**Status: source committed, not executed.** Next audit cross-kind resource recursion and cleanup paths; distinguish a genuine stack leak from intentional per-kind cycle handling before changing production code.



### L670 progress — Marker/Mask cross-kind cycle cleanup (2026-12-17)

Added a parsed-document/shared-budget regression for a Marker whose masked content references that same Marker again. The nested Marker must fail closed at the active reference, while the outer Marker remains visible and the render-wide Mask/reference/pixel counters unwind to zero. Test remains in `marker_test.go`.

**Status: source committed, not executed.** Next extend cleanup assertions to an error path inside nested Marker resource rendering and verify a subsequent retry with the same parsed document and budget.



### L671 progress — Marker descendant error cleanup and retry (2026-12-17)

Added a failure-path integration regression: a malformed transform in a Marker child forces rendering to return `ErrUnsupportedTransform` after the Marker reference scope and isolated surface have been acquired. The test checks reference stacks and temporary pixel reservations return to zero, repairs the parsed child node, and retries with the same document and budget; the Marker must then paint successfully. Test remains in `marker_test.go`.

**Status: source committed, not executed.** Next audit equivalent error cleanup in nested Mask/ClipPath and Filter resource renderers, prioritizing shared-budget retry coverage over duplicating Marker-only cases.


### L672 progress — Mask descendant failure cleanup and retry (2026-12-17)

- Added a grouped regression in the existing `mask_test.go` that injects a non-finite transform into Mask content after the Mask has acquired its isolated surfaces and reference scope.
- The test asserts `ErrUnsupportedTransform`, empty Mask/Filter/use/clip stacks, and zero temporary pixel reservations after failure.
- It then repairs the same parsed Mask child and retries with the same document and render budget, asserting successful target painting and complete cleanup.
- No new test file was introduced; production code was unchanged because this slice targets an existing deferred-unwind contract.

**Status: test source committed, not executed.** Continue with equivalent ClipPath and Filter failure/retry cases in their existing test files. Local Go validation and independent renderer comparison remain pending.


### L673 progress — ClipPath descendant failure cleanup and retry (2026-12-17)

- Added a grouped regression in the existing `clip_test.go` that injects a non-finite transform into ClipPath geometry after isolated surfaces and the ClipPath reference scope have been acquired.
- The test asserts the transform error and verifies ClipPath/use stacks, Mask/Filter stacks, and temporary pixel reservations return to zero.
- It repairs the same parsed ClipPath child and retries with the same document and budget, verifying the target paints successfully.
- No new test file was introduced; production code was unchanged because this slice verifies the existing deferred cleanup path.

**Status: test source committed, not executed.** The Filter path already has nested failure/retry coverage in `filter_test.go`; next compare its assertions against these resource-wide invariants and add any missing caller-stack preservation case.


### L674 progress — Resource failure rollback parity (2026-12-17)

- Strengthened the L672 Mask and L673 ClipPath retry tests to seed a caller-owned `useStack` scope and verify it survives both failure and success.
- Confirmed existing Filter regressions in `filter_test.go` cover nested `feImage` failure phases, same-state retry, and caller-owned use-reference preservation at the shared depth boundary.
- Mask, ClipPath, and Filter tests remain grouped in their existing module test files. No new test files or production changes were needed.

**L629 source-level acceptance criteria covered — unverified.** Local Go execution, vet, race/fuzz checks, and independent renderer comparisons remain pending. Next audit mixed-kind reference cycles and depth accounting across `<use>`, ClipPath, Mask, Filter, Pattern, Marker, and `feImage`.


### L675 progress — Marker in mixed SVG reference-depth coverage (2026-12-17)

- Extended the grouped mixed-depth regression in `mask_test.go` to include a Marker reference nested inside Mask content.
- The Marker child simultaneously enters an inner ClipPath and Filter/`feImage`; an optional nested Mask supplies the one-beyond-boundary case.
- The test retains one-below, exact-limit, and one-over scenarios and exercises same-document/same-budget retry after depth rejection.
- This validates that Marker references, represented in the shared use-reference stack, contribute to aggregate depth alongside ClipPath, Mask, Filter, and `feImage`.
- No production change or new test file was required.

**Status: source committed, not executed.** Next audit contextual Pattern build scopes when Pattern tiles create fresh local use/clip maps.


### L676 progress — contextual Pattern respects caller-owned resource depth (2026-12-17)

- Extended the existing `TestContextualPatternBuildDepthIsBounded` in `pattern_test.go`.
- Added a last-available-slot case where a Pattern build succeeds while caller-owned reference scopes already consume all but one slot; the caller count remains unchanged after tile publication and cache close.
- Added an at-limit case where the Pattern build is rejected without changing caller scope count, publishing cache entries, or reserving temporary pixels.
- This covers the render-wide counter used when contextual Pattern tiles create fresh local use/clip maps.
- Existing Marker-backed Pattern paint coverage already exercises host ClipPath and Mask composition; nested host Filter/`feImage` integration remains for L632.

**Status: source committed, not executed.** No production change or new test file was needed.


### L677 progress — Pattern-backed Marker under host Filter/feImage (2026-12-17)

- Extended the existing grouped Marker/Pattern pixel regression in `marker_test.go` with a host Filter that resolves a same-document `feImage` and composites it with `SourceGraphic`.
- The Marker content continues to paint a contextual Pattern; the same render now exercises Pattern, Marker, host Filter, and feImage reference scopes together.
- Existing assertions cover opaque Pattern paint, transparent tile gaps, and host ClipPath/Mask exclusion.
- Renamed the test to `TestPatternMarkerPaintRespectsHostClipPathMaskAndFilter` to reflect the complete composition.
- No new test file or production code change was needed.

**Status: source committed, not executed.** Failure/retry and explicit cache cleanup assertions are carried into L633.


### L678 progress — Pattern/Marker/Filter failure cleanup and retry (2026-12-17)

- Added `TestPatternMarkerFilterFailureReleasesCacheAndAllowsRetry` in the existing `marker_test.go`.
- The fixture reaches Pattern-backed Marker painting before the host Filter fails to resolve a same-document `feImage`.
- Checks failed-render cleanup for Filter/Mask stacks, render-wide reference scopes, temporary pixels, and active Pattern build markers.
- Repairs the same parsed tree's `feImage` href and retries with the same render budget; checks the Pattern-backed Marker pixel and cache-close pixel accounting.
- No new test file or production change.

**Status: source committed, not executed.** Next strengthen completed-cache-entry invariants and sibling isolation.


### L679 progress — completed Pattern cache entry checks (2026-12-17)

- Strengthened the existing Pattern-backed Marker/host Filter failure-and-retry regression.
- Every retained cache entry is checked for a valid tile, matching bounds, positive pixel count, and release callback after failure and after retry.
- Successful retry must retain at least one completed contextual Pattern tile before cache close.
- Source committed, not executed; no production change.

Remaining: add sibling Marker isolation and deterministic failure inside Pattern tile construction.


### L680 progress — Pattern tile failure, sibling isolation, and retry (2026-12-17)

- Extended `TestPatternContextFailureGenerationDoesNotPoisonLaterBuilds` in existing `pattern_test.go`.
- After a deterministic unsupported Pattern child failure, asserts no cache entry, cache pixels, temporary reservation, build marker, or active reference scope remains.
- Builds an independent healthy Pattern and checks its opaque green tile pixel, proving sibling isolation.
- Repairs the original Pattern and retries with the same budget; checks the opaque blue tile pixel and scope cleanup.
- No production change or new test file.

**Status: source committed, not executed.**


## Next phase — L681: CSS custom-property substitution for root and nested viewport mapping

1. Audit CSS variable substitution at the viewport-property boundary. The general CSS resolver already supports nested `var()`, fallback chains, inherited custom properties, and cycle detection, but `computedPreserveAspectRatio` currently reads the winning declaration without substituting variables.
2. Add grouped root and nested-`svg` render regressions in the existing `engine_viewport_test.go`: direct custom-property substitution, nested fallback, inherited custom-property values, and cyclic/missing-variable behavior.
3. Keep presentation-attribute behavior distinct from CSS declarations; do not silently reinterpret malformed presentation attributes as valid CSS tokens.
4. If a resolved CSS value is valid, route it through the existing `parsePreserveAspectRatio` implementation and verify exact pixel placement for alignment and meet/slice behavior.
5. Keep all cases in the existing viewport test file. No new test file. Run focused and full Go tests when a local Go execution environment is available; CI failures remain non-blocking per project direction.

Acceptance: valid custom-property values and fallback chains affect root/nested viewport mapping consistently; failed variable substitution does not leak state or accidentally reuse a malformed declaration. Runtime and independent-renderer validation remain required.


### L681 progress — preserveAspectRatio CSS custom-property substitution (2026-12-17)

- Updated `computedPreserveAspectRatio` to resolve CSS `var()` substitutions before interpreting the viewport mapping value.
- An unresolved or cyclic variable now follows invalid-at-computed-value behavior for this non-inherited property and uses the initial centered `xMidYMid meet` value.
- Added one grouped test in the existing `engine_viewport_test.go` for root substitution, nested fallback, inherited custom-property values, cyclic fallback, and unresolved-variable behavior. Pixel probes distinguish left/right/center alignment.
- No new test file was created. Source commits: `f61370e` and `ac2afbe`.

**Status: source committed, not executed.** Focused/full Go tests, vet, and independent renderer comparison remain pending.


## Next phase — L682: root SVG width/height CSS custom-property sizing

1. Audit root intrinsic-size and viewport-dimension resolution for CSS `var()` values. `rootSVGDimensionValue` currently reads the CSS cascade but does not substitute custom properties, unlike the viewport mapping path completed in L681.
2. Add grouped public-API regressions in the existing `svg2image_test.go` for custom-property width/height pairs, nested fallback, inherited custom properties, and unresolved/cyclic values.
3. Preserve the standalone Render contract: `Options.Width` / `Height` are output raster dimensions, not an external CSS containing block; percentages remain excluded from intrinsic absolute dimensions.
4. Distinguish an absent CSS declaration (presentation attribute remains available) from a declared but invalid-at-computed-value `var()` (the non-inherited dimension uses its initial/auto behavior rather than reviving a lower-priority declaration).
5. Keep all cases in the existing API test file; no new test file. Validate intrinsic-ratio inference and zero-viewport suppression separately.

Acceptance: root width/height custom properties participate in CSS computed sizing without changing percentage or explicit output-surface semantics. Runtime and independent-renderer validation remain required.


### L682 progress — root SVG intrinsic sizing with CSS custom properties (2026-12-17)

- Updated `rootSVGDimensionValue` to substitute CSS `var()` expressions before absolute-length and zero-viewport evaluation.
- A declared but unresolved/cyclic variable now computes to the non-inherited dimension's initial/auto behavior instead of incorrectly reviving the presentation attribute it superseded.
- Added grouped public-API coverage in the existing `svg2image_test.go` for width/height variables, nested fallback chains, cyclic-variable fallback, and unresolved-variable auto sizing. Cases assert inferred raster width and visible output.
- No new test file was created. Source commits: `1dd5506` and `765c080`.

**Status: source committed, not executed.** Focused/full Go tests, vet, and independent renderer comparison remain pending.

## Next phase — L683: nested SVG viewport lengths and CSS custom properties

1. Audit nested `svg` viewport `x`, `y`, `width`, and `height` resolution. Confirm which values already use CSS geometry cascade and which still read raw presentation attributes.
2. Resolve custom properties only after the correct cascade winner is selected; preserve percentage bases, absolute CSS units, font-relative units, and viewport-context behavior.
3. Add grouped render regressions in existing `engine_viewport_test.go` for variable-backed placement and dimensions, inherited variables, fallback chains, and invalid computed values.
4. Verify nested viewport clipping and sibling viewport restoration remain unchanged; include non-zero viewBox origins and at least one transformed parent.
5. Keep all tests in the existing viewport module. No new test file; runtime and independent-renderer validation remain required.

Acceptance: nested SVG viewport geometry uses computed CSS values consistently without changing its containing-viewport percentage basis or leaking viewport state.


### L683 progress — nested SVG viewport CSS custom-property lengths (2026-12-17)

- Added `nestedSVGViewportProperty` to resolve CSS custom-property substitution after selecting the winning nested viewport declaration.
- Nested SVG `x`, `y`, `width`, and `height` now use computed values while retaining the containing viewport as the percentage basis. Unresolved/cyclic values use the existing initial fallback behavior (zero for x/y, auto-sized containing viewport for width/height).
- Added grouped render coverage in the existing `engine_viewport_test.go` for inherited variables, nested SVG placement and dimensions, transformed parent coordinates, fallback chains, invalid variables, and left/right/bottom clipping boundaries.
- No new test file was created. Source commits: `16ba26d`, `836f92d`, and `4f22092`.

**Status: source committed, not executed.** Focused/full Go tests, vet, and independent renderer comparison remain pending.

## Next phase — L684: SVG image geometry custom-property substitution

1. Audit the SVG 2 CSS geometry-property path for `image` and confirm whether x/y/width/height currently substitute custom properties after cascade selection.
2. Add grouped tests in the existing `image_element_test.go` for inherited custom properties, nested `var()` fallback, and invalid/cyclic substitutions.
3. Verify image viewport clipping, preserveAspectRatio mapping, intrinsic auto sizing, and temporary-resource cleanup remain unchanged.
4. Reuse existing embedded raster fixtures/data URIs and avoid introducing new test files or duplicate image fixtures.

Acceptance: SVG image geometry properties resolve computed CSS custom-property values without changing resource decoding, viewport percentage bases, or image allocation accounting. Runtime and independent-renderer validation remain required.


### L684 progress — SVG image geometry CSS custom-property substitution (2026-12-17)

- Updated the shared `svgGeometryProperty` resolver to substitute custom properties after CSS cascade selection. This covers SVG image geometry and the basic-shape / reference geometry call sites that share the same helper.
- Invalid-at-computed-value `var()` expressions now use the geometry property's existing initial-value fallback instead of reviving a superseded presentation attribute.
- Added a grouped render/bounds regression in the existing `image_element_test.go` for inherited custom properties, nested fallback, x/y/width/height resolution, and image-boundary pixel probes.
- No new test file was created. Source commits: `7399201` and `b38ebcf`.

**Status: source committed, not executed.** Focused/full Go tests, vet, and independent renderer comparison remain pending.

## Next phase — L685: CSS custom-property geometry cross-module audit

1. Audit every `svgGeometryProperty` caller (basic shapes, image, use, and geometry-bound prepasses) for consistent computed-value substitution and viewport context.
2. Add compact cross-module render regressions for variable-backed basic-shape coordinates/radii and `use` x/y placement, grouped in existing module test files.
3. Verify geometry bounds and raster output use identical resolved values, including inherited custom properties and invalid/cyclic fallback.
4. Preserve percentage reference bases and font-relative length handling; do not broaden CSS variable behavior to unrelated XML attributes or unsupported CSS grammar.
5. Keep tests consolidated in existing test files. No new per-case files; runtime and independent-renderer validation remain required.

Acceptance: all existing SVG geometry call sites that use the shared property resolver agree on computed CSS custom-property values in both measurement and rendering.


### L685 progress — cross-module CSS geometry custom-property audit (2026-12-17)

- Completed the shared geometry-property call-site audit and found a remaining gap: `line` x1/y1/x2/y2 were still read directly from XML attributes in both the geometry-bounds prepass and raster renderer. Both paths now use `svgGeometryProperty`, including CSS cascade and `var()` substitution.
- Fixed `<use>`-instantiated `symbol` viewport width/height overrides in both geometry measurement and painting. The use host's computed geometry values are now resolved through the same helper before validation and copying into the symbol viewport instance.
- Added grouped tests in existing `engine_viewport_test.go` and `use_test.go` for inherited custom properties, line endpoints, use x/y placement, symbol viewport dimensions, geometry bounds, and raster pixel boundaries.
- Updated the shared resolver comment to document its cross-module role. No new test file was created. Source commits: `6a1c470`, `58f04d0`, `c06655e`, `977ff7f`, and `ca84f35`.

**Status: source committed, not executed.** Focused/full Go tests, vet, and independent renderer comparison remain pending.

## Next phase — L686: CSS geometry computed-value consistency and invalid-value regression matrix

1. Add explicit invalid/missing/cyclic custom-property tests for line coordinates and `<use>` geometry, ensuring computed-value invalidation uses initial values and does not revive presentation attributes.
2. Audit remaining geometry-property paths that may bypass `svgGeometryProperty`, including any legacy bounds helpers or special rendering branches; convert only genuine CSS geometry properties, not XML-only attributes such as `points` or path data.
3. Add compact tests for stylesheet declarations, duplicate declarations/cascade priority, and custom-property fallback in the affected modules.
4. Confirm the same resolved values are consumed by bounds measurement, clipping/effect prepasses, and final rendering; preserve viewport percentage bases and font-relative lengths.
5. Keep tests grouped in existing module test files; no new test file. Runtime and independent-renderer validation remain required.

Acceptance: supported SVG CSS geometry properties have a consistent computed-value path across every consumer, with no raw-attribute bypass in measurement or painting.


### L686 progress — invalid computed CSS geometry regression matrix (2026-12-17)

- Added grouped negative-path coverage for `line` geometry: missing and cyclic `var()` values use the initial coordinate value and do not revive overridden presentation attributes.
- Added grouped negative-path coverage for `<use>` x/y: missing and cyclic custom-property values compute to zero rather than falling back to the XML x/y attributes. Both geometry bounds and raster output are asserted.
- Existing L685 positive-path tests cover stylesheet/inherited custom properties, line endpoints, use placement, symbol viewport dimensions, and geometry/raster parity. Raw x1/y1/x2/y2 attribute reads have been removed from the renderer and bounds paths.
- Tests remain consolidated in existing `engine_viewport_test.go` and `use_test.go`; no new test file.

**Status: source committed, not executed.** Focused/full Go tests, vet, and independent renderer comparison remain pending.

## Next phase — L687: geometry property cascade and CSS-wide keyword audit

1. Verify the shared geometry resolver applies CSS-wide keywords (`inherit`, `initial`, `unset`, `revert`, `revert-layer`) according to property inheritance and cascade support, rather than treating them as numeric lengths.
2. Add grouped cascade tests for geometry properties on basic shapes, lines, images, and `use`, including stylesheet versus presentation attribute versus inline style precedence and duplicate declarations.
3. Verify custom-property substitution occurs after cascade winner selection and that invalid-at-computed-value declarations do not resurrect lower-priority declarations.
4. Keep the scope limited to implemented CSS grammar and supported geometry properties; record unsupported cascade layers or keyword behavior explicitly rather than claiming full CSS conformance.
5. Keep tests in existing module test files. Runtime, full-suite, vet, and independent renderer validation remain required.

Acceptance: geometry properties have documented, consistent cascade and computed-value behavior across their supported element families.


### L687 progress — CSS-wide keywords for SVG geometry properties (2026-12-17)

- Extended `svgGeometryProperty` to interpret CSS-wide computed-value keywords. Explicit `inherit` resolves the parent's computed geometry property; `initial` and non-inherited `unset` select the property's initial geometry value (represented as the renderer's empty/zero-or-auto input). `revert` and `revert-layer` currently map to the renderer's initial fallback where no lower-origin/layer value is exposed by the geometry accessor.
- Added grouped tests in existing `engine_viewport_test.go` for explicit inheritance, initial/unset not reviving presentation attributes, and stylesheet declarations overriding presentation attributes.
- No new test file was created. Source commits: `ce5f04c` and `b851170`.

**Status: source committed, not executed.** Focused/full Go tests, vet, and independent renderer comparison remain pending. The `revert-layer` case still needs a more complete cascade-layer-specific regression and must not be considered fully conformant yet.

## Next phase — L688: cascade-layer and inline CSS-wide keyword semantics

1. Audit the interaction of inline `revert` / `revert-layer` with stylesheet declarations, presentation attributes, importance, and cascade layers.
2. Implement rollback to the correct earlier cascade origin/layer rather than treating every geometry `revert-layer` as an initial value.
3. Add compact grouped tests for layered geometry declarations, inline styles, `!important`, and duplicate declarations; keep them in existing viewport/geometry test files.
4. Confirm `inherit`, `initial`, `unset`, `revert`, and `revert-layer` behavior is consistent for line, shape, image, and use geometry consumers.
5. Record unsupported cascade features explicitly; do not claim full CSS cascade conformance without independent validation.

Acceptance: geometry CSS-wide keywords roll back to the correct modeled cascade level, and remaining unsupported cascade-origin behavior is documented precisely.


### L688 progress — inline CSS cascade rollback (2026-12-17)

- Refactored stylesheet property lookup to accept an excluded-layer set, allowing inline `revert-layer` to roll back the unlayered author layer and reveal the strongest remaining layered declaration.
- Updated style-attribute winner selection to preserve source order among declarations of equal importance and correctly retain an earlier `!important` declaration when followed by a normal declaration.
- Added grouped regression tests in existing `engine_viewport_test.go` for inline `revert-layer` exposing a layered geometry declaration, `!important` surviving a later normal duplicate, and last-declaration wins for equal importance.
- Source commits: `1a52faf`, `62295cf`.

**Status: source committed, not executed.** Go tests, vet, and renderer comparison have not been run. The current implementation models author styles and presentation attributes; user-origin and UA-origin stylesheets are not modeled, so `revert` remains limited to the renderer's initial-value fallback. Inline `revert-layer` with important layered declarations and nested layer ordering still require additional focused coverage.

## Next phase — L689: CSS cascade rollback across geometry element families

1. Extend the rollback regression matrix from line geometry to basic shapes, images, nested SVG viewports, and `use` symbol viewport overrides.
2. Verify normal and important layer ordering, nested layers, anonymous layers, and unlayered declarations for the supported parser subset.
3. Verify stylesheet `revert` and `revert-layer` behavior when presentation attributes are present, without incorrectly resurrecting declarations from the rolled-back origin/layer.
4. Consolidate duplicate style-attribute declaration handling so geometry and custom-property resolution share consistent importance/source-order rules where appropriate.
5. Document unsupported user-origin/UA-origin behavior and unsupported CSS syntax rather than claiming complete CSS cascade conformance.

Acceptance: all implemented geometry consumers use the same cascade rollback semantics, with unsupported cascade origins and syntax explicitly identified.


### L689 progress — geometry cascade layer coverage (2026-12-17)

- Extended the stylesheet winner metadata with its effective cascade-layer rank. Inline declarations now correctly lose to important declarations in named cascade layers, while inline important declarations still win over unlayered stylesheet important declarations by specificity.
- Added grouped tests in the existing `engine_viewport_test.go` covering inline `revert-layer` across rect, image, use, and line geometry properties, plus important declarations in ordered layers outranking inline `!important`.
- Source commits: `62fdd2f`, `d1166c1`, `0c5c9d5`, `9ba724b`.

**Status: source committed, not executed.** No Go test, vet, or independent renderer run has been performed. The new cases verify shared geometry-property resolution paths, but they do not establish full paint/bounds behavior for every element family. Nested layer rollback, anonymous layers, and mixed important/normal layer rollback remain to be audited.

## Next phase — L690: nested and anonymous cascade-layer rollback

1. Test named nested layers and anonymous layers with `revert-layer`, including rollback through multiple consecutive layers.
2. Test important layer order in nested layers and confirm the first declared layer wins among important declarations.
3. Verify unlayered normal and important declarations interact correctly with layered declarations and inline styles.
4. Extend rollback behavior to geometry properties consumed by nested SVG viewports and `use` symbol viewport sizing.
5. Record unsupported cascade syntax and origins precisely; run focused Go tests and full suite when execution is available.

Acceptance: layer rollback follows the implemented CSS cascade ordering for named, nested, anonymous, important, and unlayered declarations, with geometry consumers sharing one resolver.


### L690 progress — nested and anonymous CSS cascade-layer rollback (2026-12-17)

- Added grouped regression coverage to the existing `engine_viewport_test.go` for named nested layers, multiple anonymous layers, nested `revert-layer`, repeated rollback across consecutive layers, and important declarations in nested layers.
- The tests exercise the shared `svgGeometryProperty` resolver; they also check that important declarations in earlier nested layers outrank later nested layers and inline `!important` under the currently modeled author cascade ordering.
- No production source change or new test file was needed in this slice: the audit produced targeted conformance tests for the existing layer-tree ordering and rollback implementation.
- Test execution, full Go suite, `go vet`, and independent browser-renderer comparison have **not** been performed. Treat this as test coverage added, not runtime conformance proven.

## Next phase — L691: cascade-layer statement ordering and cross-stylesheet identity

1. Audit named layer ordering statements (`@layer a, b;`) across multiple style elements and verify first declaration order is stable even when layer blocks are encountered later.
2. Verify anonymous layer identity remains unique across style elements and nested contexts, while repeated references to the same named nested layer merge into one layer.
3. Add compact grouped tests in the existing `engine_viewport_test.go` for ordering statements before/after layer blocks, repeated named paths, anonymous-layer isolation, and both normal/important declarations.
4. Verify rollback does not accidentally cross from one anonymous layer into another or discard declarations from a distinct named nested layer.
5. Keep user-origin/UA-origin stylesheets and unsupported at-rule syntax explicitly out of the conformance claim; run focused tests, full suite, vet, and an independent browser comparison when execution is available.

Acceptance: supported layer-order statements, nested named-layer identity, and anonymous-layer identity produce deterministic rollback results across multiple embedded style elements, with unsupported CSS cascade features documented rather than implied.


### L691 progress — CSS layer order statements and cross-stylesheet identity (2026-12-17)

- Added grouped regressions to the existing `engine_viewport_test.go` for `@layer early, late;` ordering declared in one style element and populated in later style elements.
- Covered normal declarations (later layer wins), important declarations (earlier layer wins), repeated named-layer blocks merging into one layer, and `revert-layer` in a second anonymous layer exposing the first anonymous layer.
- No new test file was created. The existing shared layer registry in `collectCSSRules` is exercised across all style elements in the SVG tree.
- Source test commit: `db534b71c3f9c1bc88b58565d60d504339d96268`. Runtime tests, full suite, vet, and independent browser comparison remain **not executed**; this is regression coverage added, not a verified conformance claim.

## Next phase — L692: CSS layer-name parsing and malformed layer at-rules

1. Audit the supported grammar for layer-order statements and nested layer names, including whitespace, comma lists, dotted paths, empty names, and malformed declarations.
2. Ensure malformed layer names or statements are rejected without silently creating incorrect layer identities or changing the order of subsequent valid layers.
3. Add compact tests to the existing `engine_viewport_test.go` for valid nested order statements, repeated paths, invalid empty list entries, and malformed at-rule recovery.
4. Check escaped identifiers and comments around layer names against the parser's documented CSS subset; implement only cases that can be handled consistently by the existing tokenizer.
5. Document unsupported CSS layer syntax and retain the explicit limitation that user-origin/UA-origin cascade is not modeled.

Acceptance: valid supported layer names and order statements have stable identity/order across style elements; malformed layer syntax does not corrupt following valid rules, and unsupported syntax is clearly recorded.


### L692 progress — CSS cascade layer-name validation and error recovery (2026-12-17)

- Added a focused layer-name parser for the supported dotted-identifier subset. Named layer blocks and comma-separated order statements now validate every component before registering a layer.
- Layer-order statements are treated atomically: an empty or malformed entry prevents partial registration, so an invalid list cannot silently reorder otherwise valid layers. Malformed named blocks are skipped while parsing resumes after their closing brace.
- Comma splitting now respects CSS identifier escapes. Escaped dots are deliberately rejected because the current internal dotted-path representation would otherwise alias an escaped dot inside an identifier with a nested-layer separator; this limitation remains explicit.
- Added grouped tests to the existing `engine_viewport_test.go` for nested order statements, empty list entries, malformed names, and recovery to later valid layer rules. No new test file was added.
- Source commits: `1239adb5759080ebb6ca10fae1a71361822ddb6e` and `4c886e4244ef0b025471929a3e99bdc063d882ec`.
- Tests, full suite, vet, and independent browser comparison remain **not executed**. The implementation and test cases are committed but not runtime-verified.

## Next phase — L693: cascade-layer identity and CSS escape conformance

1. Replace or safely extend the dotted internal layer-path representation so escaped dots in CSS identifiers cannot alias nested layer separators.
2. Verify CSS escape decoding, case sensitivity, repeated named-layer identity, and nested anonymous-layer identity.
3. Audit recovery boundaries for malformed nested blocks and escaped delimiters without consuming following valid at-rules.
4. Add compact tests to the existing `engine_viewport_test.go`; avoid new test files.
5. Keep the supported CSS grammar and unsupported user-origin/UA-origin cascade behavior explicit; run focused tests and the full suite when execution is available.

Acceptance: valid escaped CSS layer identifiers preserve distinct identities from nested paths, malformed syntax recovers deterministically, and all remaining parser-subset limitations are documented.


### L693 progress — escaped CSS layer identity and prelude comments (2026-12-17)

- Replaced dotted-string layer identities with length-prefixed path segments. A decoded identifier containing a literal dot (for example, an escaped dot in CSS source) is now distinct from a nested layer path with two segments.
- Layer parent relationships are recorded explicitly in the layer registry; final nested-layer ordering now groups children using that parent map instead of guessing ancestry from the last literal dot.
- Layer-name parsing now returns validated decoded segments, preserving CSS case sensitivity. Repeated named paths continue to reuse the same segment sequence; anonymous nested layers remain unique.
- Layer block and order-statement preludes now pass through the existing CSS comment stripper before parsing. Escaped delimiters remain handled by the identifier escape scanner.
- Added tests in the existing `engine_viewport_test.go` for escaped-dot versus nesting segment parsing, case-sensitive names, and comments in layer preludes. No new test file was created.
- Source commits: `42a5ecd618773cfa2ddbac863f00f748a6cfca18`, `ee3bb8383b775eab2d5be2dd6a8df21cf5490766`, `c6155ba4d1007269bf9a67be66afe65d765f54ce`, `ddca66be8769980aa3f64568b9616dc72546befd`, and `97bc6f854a89035d7d25bb01253966a096282543`.
- Tests, full suite, vet, and independent browser comparison have **not** been executed. Do not treat this implementation as runtime-verified.

## Next phase — L694: cascade-layer tree ordering and rollback semantics

1. Audit the layer tree's ordering algorithm against CSS Cascade: sibling layer order, nested sublayer order, and the implicit declarations directly in a parent layer.
2. Verify `revert-layer` behavior when the previous candidate is in a sibling layer, a parent layer's own declaration set, an unlayered rule, or an inline style.
3. Verify important declarations reverse layer order consistently for nested and anonymous layers.
4. Add a compact matrix to `engine_viewport_test.go`; keep all layer tests grouped in this existing file.
5. Document any unsupported layer-order edge cases; run focused tests and the full suite when an execution environment is available.

Acceptance: explicit parent relationships and flattened layer ranks agree with tested normal/important cascade precedence, and rollback selects the correct prior candidate without conflating distinct escaped identifiers.


### L694 progress — cascade-layer tree order and element-attached precedence (2026-12-17)

- Audited the flattened nested-layer order against CSS Cascade Level 5: nested sublayers are ordered before the implicit sublayer containing declarations directly in their parent layer; the parent’s own declarations therefore win later in normal order, while earlier nested layers win in important order.
- Corrected an existing precedence error in the geometry cascade resolver: inline !important declarations are element-attached author declarations and outrank stylesheet declarations of equal importance, including important declarations in explicit cascade layers. Normal inline declarations still lose to important stylesheet declarations.
- Corrected custom-property ranking used by var() in geometry values so inline custom-property declarations retain element-attached precedence while important stylesheet declarations still reverse the order of explicit layers and unlayered declarations.
- Added grouped regressions in engine_viewport_test.go for inline important geometry, normal/important parent-vs-child layer ordering, and custom properties supplied by first/second/unlayered/inline declarations. Updated the earlier incorrect inline-important expectation.
- No new test file was created. Go tests, full suite, vet, and browser comparison remain **not executed**; this work is source and regression-test coverage, not a runtime conformance claim.
- Reference basis: CSS Cascade Level 5, sections 6.1 and 6.4.3; the spec places element-attached styles ahead of style-rule declarations at equal importance and orders nested layers before the implicit parent sublayer.

## Next phase — L695: rollback boundaries and cross-layer keyword behavior

1. Verify revert-layer on inline declarations, unlayered stylesheet declarations, named nested layers, and anonymous nested layers.
2. Verify that rollback removes only the winning layer's declarations and exposes the correct next candidate, including parent implicit sublayers.
3. Audit CSS-wide keywords (revert, revert-layer, inherit, unset, initial) through custom properties and geometry var() substitution.
4. Add compact grouped regression cases to engine_viewport_test.go; avoid adding new test files.
5. Keep user-origin and UA-origin cascade explicitly outside the current model, and document any unresolved keyword behavior.

Acceptance: rollback boundaries are deterministic for supported author-layer cases, element-attached precedence is consistent for direct and custom-property-backed geometry, and unsupported origins are not implied to be implemented.

### L695 progress — inline rollback boundaries and custom-property CSS-wide keywords (2026-12-17)

- Corrected inline revert-layer handling for geometry properties. An element-attached declaration now rolls back only the element-attached style and then consults the complete stylesheet cascade; it no longer incorrectly excludes the unlayered stylesheet layer. This also matches the special rule for important declarations in a style attribute: reverting the inline important declaration does not discard intervening author-origin important layer declarations.
- Added TestGeometryInlineRevertLayerBoundaries to the existing geometry test file. It covers normal and important inline revert-layer against both layered and unlayered stylesheet declarations, including custom properties consumed through var().
- Added TestGeometryCustomPropertyCSSWideKeywordResolution for inherit, unset, revert, and initial on custom properties, including invalid-at-computed-value behavior with a var() fallback.
- Custom-property revert-layer continues to remove candidates from the winning layer identity only; inline declarations use a distinct identity, so their rollback exposes stylesheet candidates without conflating the unlayered layer.
- No test files were added. Tests, full suite, vet, and independent browser comparison remain **not executed**. UA/user origins and animation origin are not modeled; revert behavior is consequently limited to the currently modeled author/inheritance behavior.
- Reference: CSS Cascading and Inheritance Level 5, §7.3.5, including the special behavior of revert-layer in important element-attached styles: https://www.w3.org/TR/css-cascade-5/#revert-layer

## Next phase — L696: rollback and specificity interaction matrix

1. Verify that a revert-layer winner rolls back its entire current layer regardless of selector specificity and declaration order, then selects the next candidate using the normal cascade criteria.
2. Verify same-layer normal/important interactions and cross-layer fallback for both ordinary geometry declarations and custom properties.
3. Verify nested and anonymous layer rollback identities remain isolated, including repeated named descendants under distinct anonymous parents.
4. Audit invalid-at-computed-value custom-property substitution and fallback behavior after a rollback.
5. Add grouped cases to engine_viewport_test.go; keep the layer/custom-property matrix together.

Acceptance: inline rollback exposes the complete stylesheet cascade, stylesheet rollback excludes only the winning layer, and specificity is applied only after origin/importance/layer ordering.
### L696 progress — rollback before specificity and anonymous identity isolation (2026-12-17)

- Added TestGeometryCascadeLayerRollbackBeforeSpecificity to verify that layer precedence is evaluated before selector specificity, and that revert-layer removes the winning layer before the next candidate is selected. The cases cover normal declarations, important declarations, and custom properties.
- Added TestGeometryAnonymousLayerRollbackIdentityAndInvalidVar for same-named child layers under distinct anonymous parents, plus invalid-at-computed-value custom-property substitution after a revert-layer rollback.
- Confirmed from the implementation that stylesheetPropertyExcludingLayers re-runs the full candidate comparison after excluding the winning layer, so specificity and source order are recalculated among the remaining candidates rather than reused from the removed winner.
- No new test file was created. Runtime tests, full suite, vet, and browser comparison remain **not executed**.

## Next phase — L697: CSS-wide keyword cascade integration

1. Audit revert and revert-layer handling for stylesheet declarations at both normal and important levels, including the transition from important candidates to normal candidates after rollback.
2. Verify custom-property inheritance and invalid-at-computed-value behavior when a CSS-wide keyword wins after specificity and layer sorting.
3. Check direct geometry properties and custom-property-backed geometry against the same cascade outcome.
4. Document the exact boundary where unsupported UA/user origins and animation-origin rollback prevent full CSS-wide keyword conformance.
5. Keep tests grouped in engine_viewport_test.go.

Acceptance: the candidate list is re-evaluated after each rollback, and the remaining declarations are resolved using the ordinary cascade ordering without stale specificity or layer-rank state.
### L697 progress — stylesheet rollback and CSS-wide keyword integration (2026-12-17)

- Added TestGeometryStylesheetRevertLayerAcrossImportanceLevels. It exercises a winning important revert-layer in the first layer, then verifies that the entire winning layer is removed—including its normal declaration—and the next important layer supplies the value. The same matrix is applied to custom properties consumed by var().
- Added TestGeometryStylesheetRevertAndCustomPropertyInheritance. It checks that stylesheet-origin revert does not leak an SVG presentation attribute back into the computed geometry value, while a reverted custom property inherits the ancestor's computed custom-property value.
- Audited stylesheetPropertyExcludingLayers: each rollback iteration excludes the complete layer identity and recomputes the winning candidate from the remaining rules, including importance, layer rank, specificity, and source order. cssCustomPropertyValue performs equivalent whole-layer candidate removal for custom properties.
- This renderer models author-origin stylesheet rules and element-attached styles, not UA/user origins, animation origin, or transition origin. Consequently revert cannot reproduce a real user/UA-origin value; for direct geometry properties it resolves to the property initial behavior, while inherited custom properties fall back to the ancestor's computed value. This limitation is explicit and is not counted as complete cross-origin CSS conformance.
- Tests remain grouped in engine_viewport_test.go. No new test file was added. Go tests, full suite, vet, and independent browser comparison remain **not executed**.
- Specification: CSS Cascading and Inheritance Level 5 §§7.3.4–7.3.5: https://www.w3.org/TR/css-cascade-5/#revert-layer

## Next phase — L698: SVG presentation attributes and author cascade integration

1. Verify the presentation-attribute origin ordering against author stylesheet rules and element-attached style declarations for normal and important declarations.
2. Verify revert-layer in unlayered author rules reveals the presentation-hint value where the SVG host-language mapping requires it, while revert removes the author-origin presentation hint as well.
3. Verify custom properties are not sourced from SVG presentation attributes and remain inherited custom properties.
4. Check duplicate presentation attributes, CSS property name normalization, and geometry aliases against the same computed-value path.
5. Keep tests grouped in engine_viewport_test.go and document unsupported UA/user/animation origins without overstating conformance.

Acceptance: SVG presentation attributes enter the modeled cascade at their specified author-presentational-hint position; style attributes and stylesheet declarations override them according to origin/importance/layer ordering, and rollback keywords reveal only the origins/layers they are specified to reveal.



SVG presentation-attribute cascade update (L698, 2026-12-17): added grouped source regressions in `engine_viewport_test.go` for author stylesheet and inline-style precedence over geometry presentation attributes, layered/unlayered `revert-layer`, `revert`, CSS property-name normalization, and the rule that XML attributes resembling custom-property names do not define CSS custom properties. Existing cascade behavior passed source review, but local Go execution and independent-renderer checks remain pending. The next audit (L699) is explicitly scoped to SVG 2 §6.6 attribute applicability, geometry-element restrictions, and namespace gating; the current L698 tests do not close those gaps.




SVG geometry presentation-attribute applicability update (L699, 2026-12-17): `engine.go` now gates geometry XML attributes by SVG namespace and the SVG 2 §6.6 element matrix: `cx`/`cy` on circle/ellipse, `r` on circle, and `x`/`y`/`width`/`height` on foreignObject/image/rect/svg/symbol/use. CSS stylesheet and style-attribute declarations remain independent of this XML-attribute gate. A grouped positive/negative matrix was added to `engine_viewport_test.go`; no test file was added. Runtime tests and independent-renderer validation remain pending. General non-geometry presentation-attribute mapping and invalid-value handling remain open for L700.




SVG 2 presentation-attribute whitelist update (L700, 2026-12-17): `engine.go` now uses an explicit §6.6 whitelist for XML presentation-attribute fallback, including geometry-element restrictions, the animation-element `fill` exception, and `transform` / `patternTransform` / `gradientTransform` spelling mappings. The `nodeTransform` consumer now reads through the common CSS cascade. XML attribute names are case-sensitive, and `!important` in a presentation attribute invalidates its value instead of increasing priority. The SVG 1.1 `enable-background` compatibility path and the special `preserveAspectRatio` attribute remain explicit exceptions, not members of the SVG 2 presentation-attribute whitelist. Grouped tests were added to `engine_viewport_test.go`; Go execution and independent-renderer validation remain pending. Whitelist recognition is not a claim that every listed CSS property is fully implemented by the renderer.




SVG 2 presentation-attribute mapping audit (L701, 2026-12-17): corrected transform mapping to match the 2026 SVG 2 Candidate Recommendation §6.6: ordinary `transform` is not the XML presentation attribute on pattern/linearGradient/radialGradient; those elements use `patternTransform` and `gradientTransform`. Removed `mask-type` from the SVG 2 presentation-attribute whitelist because it is absent from the current §6.6 table. Confirmed foreign namespace attributes remain namespace-qualified in the XML parser and cannot alias unqualified presentation attributes; added regression coverage. Tests remain consolidated in `engine_viewport_test.go`. Runtime execution and independent-renderer checks remain pending. L702 will audit geometry CSS value grammars, initial/invalid values, and rx/ry auto behavior.




SVG geometry absolute CSS length update (L702, 2026-12-17): extended `nestedSVGLengthWithFont` to resolve `in`, `cm`, `mm`, `q`, `pt`, `pc`, and `px` using the 96dpi CSS reference pixel. Added one grouped regression in `engine_viewport_test.go` for each unit and for geometry attributes/style declarations. Existing tests already cover ellipse `auto`/negative radii and negative circle radii; those were reviewed but not duplicated. Go tests and independent-renderer checks remain pending. This does not imply support for every CSS font-relative/viewport-relative unit or math function; L703 is planned to audit those remaining value grammars.




SVG geometry invalid-dimension update (L703, 2026-12-17): negative rectangle width/height now suppress only the affected rectangle rather than aborting the entire SVG render. Added grouped rendering regressions confirming sibling geometry remains visible, and expanded the CSS absolute-length unit regression to include uppercase `Q`. Reviewed CSS Values and Units Level 4: font-relative units requiring actual glyph metrics/line-height and viewport units requiring both viewport axes remain explicitly unsupported pending context-aware resolution; no approximate em substitutions were introduced. CSS negative declaration parse-time fallback remains an open issue for L704. Go tests and browser comparison remain pending.




SVG geometry CSS grammar update (L704, 2026-12-17): introduced basic property-aware validation for `x/y/width/height/r/rx/ry` values. Malformed values and non-zero unitless CSS lengths are discarded before cascade selection, including inline declarations; an invalid later declaration does not erase an earlier valid declaration in the same rule. SVG presentation attributes retain their distinct unitless-number allowance. Corrected the negative-value interpretation against SVG 2 2026 CR §7: negative `x/y` remain valid, while negative `r/rx/ry/width/height` remain cascade winners and compute to property-specific initial values rather than falling back to lower-priority declarations. Added grouped cascade and render regressions. Full host-specific `auto` sizing, runtime tests, and browser comparisons remain pending; L705 covers the remaining host-specific used-value behavior.


L704 follow-up: the geometry token grammar now recognizes font-relative units (`rex`, `rch`, `rcap`, `ric` included), small/large/dynamic viewport unit families, and container-query units. This prevents valid dimensional tokens from being discarded as unknown units; context-dependent computed-value resolution remains outstanding for L705.


SVG geometry host-specific auto update (L705, 2026-12-17): negative `width`/`height` now resolve as `auto` at the host sizing layer. Nested SVG viewport dimensions fall back to the containing viewport; rect bounds become empty instead of returning a fatal negative-dimension error; image dimensions use intrinsic sizing and preserve aspect ratio when one or both dimensions compute to auto. The image draw path and bounds path now share the same negative-to-auto semantics, and decode hints are normalized. Added grouped tests for image sizing, nested viewport sizing, rect bounds, and negative/auto `rx`/`ry`. Runtime execution remains pending. L706 will audit geometry property applicability and symbol/use host sizing.


SVG geometry applicability update (L706, 2026-12-17): nested `svg` width/height now use XML attributes rather than CSS declarations, while outermost `svg` keeps CSS sizing and nested `svg` x/y remain CSS geometry properties. `use` x/y placement and width/height viewport overrides now consume XML attributes, not inline or stylesheet CSS declarations. Added grouped host-applicability tests. Symbol/use rendering and bounds parity, the complete property-to-element matrix, and runtime tests remain pending for L707.


SVG geometry host/cascade progress (L707–L709, 2026-12-17): CSS geometry-property applicability is now enforced separately from XML presentation-attribute applicability. CSS host filtering covers cx/cy, r, rx/ry, x/y, and width/height; XML x/y/width/height mappings retain their broader SVG 2 host set, including use, symbol, and nested svg where applicable. Stylesheet regressions cover percentage rect/ellipse radii, negative rx/ry auto behavior, and ignored declarations on unsupported hosts. These additions are implementation/test coverage only; runtime and browser validation remain pending.

SVG geometry measurement/render parity (L710, 2026-12-17): added a consolidated stylesheet regression for rect x/y/width/height, ellipse cx/cy/rx/ry, and circle cx/cy/r. The test checks analytical bounds and rendered interior pixels. Percentage reference bases are property-specific, including the normalized viewport diagonal for circle r. Transform/nested-viewport expansion, min/max sizing constraints, executable test runs, and independent browser comparisons remain outstanding. Do not treat this focused slice as complete geometry-property conformance or a verified coverage percentage.


SVG sizing constraints progress (L711, 2026-12-17): added CSS min-width/max-width/min-height/max-height used-size constraints for rect and embedded image hosts. A shared resolver handles viewport-relative percentages, custom-property substitution, explicit inherit, invalid/negative constraints, and min-over-max conflict resolution. Constraints are applied consistently in rect/image painting and analytical bounds. Regression coverage includes rect pixels/bounds, embedded-image pixels/bounds, inherited min-width, and rejection on nested svg/use. Outermost svg intrinsic sizing and foreignObject layout remain open; tests and independent browser validation have not been run.


Outermost SVG min/max sizing (L712, 2026-12-17): root intrinsic/output dimension inference now applies min-width/max-width and min-height/max-height after resolving explicit dimensions, viewBox-derived ratio, or fallback viewport. Zero root dimensions remain available for min-size override rather than being replaced prematurely by fallback dimensions. Tests cover constrained aspect-ratio inference, zero-width plus min-width, and percentage constraints against a supplied fallback viewport. Limitation: percentages cannot fully model an external containing block when Render omits an output axis; caller-specified raster dimensions remain authoritative. foreignObject embedded HTML layout is still unsupported. Go tests, vet, and independent browser comparison have not been run.


SVG image intrinsic-ratio sizing (L713, 2026-12-17): added CSS 2.1 replaced-element min/max constraint-table handling for SVG image elements when both width and height are auto. Constraints transfer through the intrinsic ratio, including simultaneous width/height violations and opposing min/max bounds. Explicit-dimension cases retain independent-axis constraints. The shared used-size result is applied to both raster painting and geometry bounds before preserveAspectRatio mapping. Tests use non-square embedded PNGs and check bounds plus rendered pixels. Remaining: embedded SVG intrinsic sizing, one-explicit/one-auto edge cases, foreignObject geometry, nested viewport percentage bases, and browser/test execution. No conformance percentage is inferred from this focused coverage.


Additional L713 sizing coverage (2026-12-17): image sizing tests now cover one-explicit/one-auto dimension behavior, nested viewport percentage min-width transfer through intrinsic ratio, and paint/bounds parity. foreignObject x/y/width/height geometry is included in analytical geometry bounds and object-bounding-box measurement, with CSS min/max constraints; embedded HTML layout and raster painting remain unsupported. Embedded-SVG intrinsic sizing and preserveAspectRatio constraint interactions remain open. Tests and browser comparison have not been executed.


PreserveAspectRatio interaction update (L713, 2026-12-17): added non-square intrinsic-image regression cases proving that min/max constraint transfer establishes the image positioning rectangle before preserveAspectRatio mapping. Tests compare default meet letterboxing with preserveAspectRatio="none" filling the constrained rectangle. At the time of this entry, broader slice/alignment coverage remained open; subsequent L713 entries add the rendered matrix and reject legacy `defer` as non-SVG-2 syntax.

### L713 — SVG image preserveAspectRatio grammar follow-up (2026-12-17)

Added a table-driven regression to the existing engine_viewport_test.go module test file. It covers all nine alignment tokens with both meet and slice, omitted meet, none with an optional meetOrSlice token, malformed token-count/alignment/mode inputs, and rejection of the legacy `defer` prefix (not part of SVG 2 grammar). This is parser-level evidence only: it does not establish rendered image alignment, slice clipping, or embedded-SVG defer behavior. Status: authored — unverified; no Go execution or independent renderer comparison is claimed. L713 remains open.

### L713 — image preserveAspectRatio rendered alignment matrix (2026-12-17)

Added `TestDrawSVGImageNineAlignmentsMeetAndSlicePixels` to the existing `image_element_test.go`. It uses a non-square 4×2 two-color embedded PNG and checks all nine alignments with both meet and slice: meet verifies vertical letterbox placement, while slice verifies full viewport coverage and left/center/right horizontal crop color. The image renderer and early validation now share `parsePreserveAspectRatio`, preventing grammar drift between validation and raster painting. Tests are authored but have not been executed in this environment. Embedded SVG viewport behavior is separately covered; external resource loading remains unsupported by design.

SVG image embedded-document viewport semantics (L713, 2026-12-17): added a rendered regression with a data-URI SVG whose explicit intrinsic dimensions have a different ratio from its viewBox, and whose root preserveAspectRatio conflicts with the referencing image. The test verifies the embedded root attribute is ignored (equivalent to none) and that the referencing image's xMinYMin/xMaxYMax alignment positions the embedded SVG viewport and its meet letterboxing. This follows SVG 2 Embedded Content: https://www.w3.org/TR/SVG/embedded.html. The parser rejects `defer`, which is not part of SVG 2 grammar; current SVG 2 preserveAspectRatio syntax is `<align> <meetOrSlice>?`: https://www.w3.org/TR/SVG2/coords.html#PreserveAspectRatioAttribute. Authored only; execution and browser comparison remain pending.

SVG 2 grammar correction (L713, 2026-12-17): `defer` was initially included in a parser regression as a legacy syntax case. Current SVG 2 defines preserveAspectRatio as `<align> <meetOrSlice>?` and does not include `defer`; the shared parser now rejects it, and the existing root viewport regression was updated to expect rejection. This is an intentional SVG 2 grammar decision, not a claim of SVG 1.1 `defer` compatibility. Embedded SVG documents ignore their own root preserveAspectRatio when referenced by `<image>`; the referencing image establishes the embedded SVG viewport. References: https://www.w3.org/TR/SVG2/coords.html#PreserveAspectRatioAttribute and https://www.w3.org/TR/SVG/embedded.html. Tests authored; execution/browser comparison pending.


SVG image overflow conformance (L713, 2026-12-17): `drawSVGImage` now clips to the positioning rectangle by default and allows the image-rendering rectangle to overflow when the computed image `overflow` is `visible`. Added rendered `slice` regressions for default clipping, the presentation attribute, and inline style. Added an analytical bounds test confirming that the `<image>` bounding box remains its positioning rectangle even when overflow is visible. This follows SVG 2 Embedded Content, which distinguishes clipping of the image-rendering rectangle by the image element from clipping of SVG graphics inside that rectangle by the referenced SVG root. Source: https://www.w3.org/TR/SVG2/embedded.html. Tests authored; execution and independent browser comparison remain pending.

SVG image overflow cascade refinement (L713, 2026-12-17): the rendered overflow matrix now covers UA-default clipping, explicit `hidden`, presentation-attribute `visible`, inline `overflow:visible`, stylesheet `overflow:visible`, and `overflow:initial` (initial value `auto`, visible behavior for image). The renderer treats `unset` as the initial `auto` value (visible behavior for image), and explicit `inherit` now follows the parent's computed overflow value. At the time of this historical entry, inheritance had not yet been implemented; later L713 entries add it. No test execution or browser comparison is claimed.

SVG image overflow inheritance (L713, 2026-12-17): added `svgImageOverflowClips` and parent-value resolution for explicit `overflow:inherit`. The resolver distinguishes the SVG image user-agent default (`hidden`) from the CSS initial value (`auto`), which maps to visible behavior for images. The rendered matrix now covers absent author declaration, hidden, scroll, visible, auto, initial, unset, stylesheet and inline rules, and inherited parent values. Tests are authored only; no runtime pass is claimed.


SVG image overflow inheritance and initial value (L713, 2026-12-17): explicit `overflow:inherit` now follows the parent computed overflow behavior, with regression cases for root visible/default and root hidden. Correct terminology: CSS initial value is `auto`; SVG 2 maps `auto` to visible behavior for image elements. The no-author-declaration case remains hidden because of the SVG user-agent stylesheet. Added explicit auto and scroll cases alongside initial/unset. No runtime test result is claimed.

SVG image overflow computed-value and cascade coverage (L713, 2026-12-17): overflow resolution now applies custom-property substitution. Unresolved/cyclic var() and invalid computed tokens fall back to initial `auto` (visible behavior for image); `clip`, `hidden`, and `scroll` clip. Rendered regressions cover custom-property substitution, unresolved variables, invalid values, `clip`, stylesheet-versus-presentation-hint precedence, inline style precedence, and important stylesheet declarations. Embedded SVG root overflow painting beyond the image-rendering viewport remains unimplemented/open. No tests have been executed in this environment.


SVG image overflow parent cascade extension (L713, 2026-12-17): the explicit inherit render matrix now checks parent overflow from the root presentation attribute, inline style, and author stylesheet, in addition to the root initial value. This complements the child-side cascade matrix and checks that `overflow:inherit` resolves the parent's computed value rather than blindly applying the image UA default. Runtime remains unverified.

SVG image overflow cascade keywords (L713, 2026-12-17): added rendered cases for inline `revert`, inline `revert-layer`, and stylesheet `revert`. These expose the lower cascade origin/UA stylesheet behavior (image UA default hidden), rather than treating CSS rollback keywords as the initial `auto` value. Referenced SVG root `overflow:visible` beyond the intrinsic image viewport remains unimplemented: the current raster target clips at the viewport and cannot yet express off-viewport source pixels while preserving intrinsic sizing.

Embedded SVG intrinsic-dimension fallback matrix (L713, 2026-12-17): `TestSVGIntrinsicAspectRatio` now covers zero and negative width/height, malformed absolute dimensions, valid viewBox fallback, and no-ratio outcomes without a valid viewBox. This supplements existing percentage/auto/missing-dimension and invalid viewBox cases. The embedded root's overflow-visible content beyond the intrinsic viewport remains an independent open rendering issue; test execution/browser comparison remains pending.


SVG image preserveAspectRatio grammar audit (L713, 2026-12-17): reconciled stale parser/render tests with SVG 2 grammar. The parser already rejects the legacy `defer` prefix; tests now explicitly reject `defer` both alone and before a valid alignment/mode. Removed the contradictory test that treated `defer` as accepted. No production change was required; embedded-root overflow-visible expansion and runtime/browser validation remain open.


Embedded SVG document-level preserveAspectRatio isolation (L713, 2026-12-17): added grouped regression coverage in image_element_test.go for `none`, `xMidYMid meet`, and `xMaxYMax slice`. The embedded document's own preserveAspectRatio must not introduce an inner letterbox; intrinsic ratio controls the resource size and the outer image element controls positioning-rectangle fitting. The embedded root overflow-visible expansion remains open pending a bounded, origin-aware raster/sampling design; arbitrary fixed overscan is not sufficient.


Origin-aware SVG image sampling (L713, 2026-12-17): image sample coordinates now include the source image Bounds().Min offset, preserving ordinary zero-origin sampling while enabling expanded embedded SVG rasters with negative or positive origins. Added a grouped regression for zero, negative, and positive bounds origins. Root overflow-visible expansion is still open; painted-content bounds must account for text, stroke extents, transforms, and resource limits before it can be enabled.


Absolute-coordinate bilinear sampling (L713, 2026-12-17): corrected bilinearImageColor to accept absolute pixel coordinates, clamp against the source image's actual Bounds, and sample those coordinates directly. Added regression coverage for negative, zero, and positive bounds origins. This resolves the coordinate-contract mismatch in the origin-aware sampling groundwork; embedded root overflow-visible expansion remains outstanding.


Embedded SVG raster viewport metadata (L713, 2026-12-17): added an internal raster wrapper that distinguishes the intrinsic viewport bounds from the full painted raster bounds. Image intrinsic sizing and preserveAspectRatio fitting now use the viewport, while the draw rectangle can later include expanded overflow-visible pixels. The current decoder sets both bounds equal, preserving existing behavior. Added grouped regression coverage for differing viewport and raster rectangles; root overflow-visible expansion is still unimplemented and runtime validation remains pending.


Embedded SVG expanded-raster coordinate mapping (L713, 2026-12-17): added a tested mapping from full raster bounds to user-space rendering bounds while preserving the intrinsic viewport's exact alignment with the image positioning rectangle. The draw loop is prepared to sample pixels beyond the intrinsic viewport; the outer image overflow property remains the independent positioning-rectangle clip. The decoder still emits unexpanded rasters, so root overflow-visible paint is not yet implemented.


Expanded SVG raster mapping hardening (L713, 2026-12-17): coordinate differences are now computed after converting rectangle endpoints to float64, avoiding signed integer overflow for extreme negative/positive origins. Invalid or non-finite mapping inputs fail closed to an empty extent. Added grouped boundary regressions; actual embedded root overflow-visible raster allocation remains unimplemented.


L713 painted-bounds preflight (2026-12-17): added a conservative subtree eligibility gate for fill-only basic geometry and simple containers. It explicitly excludes stroke/non-scaling stroke, markers, filters, masks, clip paths, text, images, use instances, and unsupported elements; display:none subtrees do not contribute. Grouped tests live in engine_viewport_test.go. This gate is preparatory only and is not yet wired to expanded-raster allocation.


L713 stroke extent groundwork (2026-12-17): added a conservative local-space expansion calculation for ordinary strokes and miter joins. Non-scaling stroke and markers remain unsupported by this calculation. Added grouped regression cases in engine_viewport_test.go. Root overflow-visible raster expansion remains pending.


L713 stroke extent follow-up (2026-12-17): added a checked float-bounds expansion primitive for validated stroke padding. Tests cover regular expansion, zero/empty bounds, invalid padding, and numeric overflow. Expanded root SVG raster allocation remains unimplemented.


L713 checked stroke-bound input matrix (2026-12-17): grouped tests now cover zero-area geometry expansion and fail-closed rejection of inverted bounds and non-finite endpoints, alongside ordinary/zero/empty expansion, invalid padding, and overflow. This validates the local bounds utility only; it does not claim SVG stroke paint extents or root overflow-visible raster expansion are implemented.

L713 empty-geometry stroke-bound correction (2026-12-17): fixed the helper to preserve empty geometry before applying the finite-bounds check. This resolves a contract mismatch where `floatBounds.finite()` necessarily returns false for `valid == false`. The existing grouped tests now include empty and zero-area geometry plus malformed bounds. This remains arithmetic groundwork, not end-to-end SVG stroke-paint coverage.

L713 stroke cap extent refinement (2026-12-17): ordinary stroke bound estimation now includes a conservative square-cap projection (√2 × half-width) and explicitly rejects unknown line-cap/line-join values. Grouped cases are in `engine_viewport_test.go`. This is not yet end-to-end stroke paint-bound or overflow-visible rendering coverage.


L713 affine bounds safety (2026-12-17): checked transformed-bounds accumulation now validates source bounds and commits the transformed rectangle atomically, avoiding partial receiver mutation on overflow. Grouped tests cover a 90-degree rotation, overflow rollback, and malformed source bounds. This improves geometry arithmetic robustness but does not yet provide end-to-end transformed stroke or overflow-visible raster coverage.


L713 transform-aware ordinary stroke bounds (2026-12-17): introduced a helper that pads local geometry bounds before applying the element affine transform. Added grouped coverage for rotation, shear, non-uniform scale, and overflow. This is conservative bounds infrastructure and is not yet wired to embedded SVG raster expansion; non-scaling stroke and marker extents remain separate work items.


L713 node-aware stroke bounds (2026-12-17): added an adapter joining computed ordinary stroke style, element-local transform, and checked geometry bounds. Marker and non-scaling stroke cases explicitly fail closed. Grouped tests cover rotated stroke bounds and unsupported paint. End-to-end traversal/raster integration remains pending; no runtime tests were executed.


L713 recursive stroke-bounds groundwork (2026-12-17): `nodeGeometryBoundsWithViewport` now supports explicit opt-in inherited ordinary-stroke expansion through group descendants. The default geometry-only behavior is retained for clip/mask/objectBoundingBox callers. Use instances fail closed in opt-in mode pending context-aware resolution. Grouped tests cover inherited stroke, transform order, and geometry-only compatibility. Embedded-SVG raster integration remains incomplete; tests were not run.


L713 ordinary stroke bounds through `<use>` (2026-12-17): opt-in recursive painted-bounds traversal now propagates computed `<use>` style into referenced subtrees and applies local stroke expansion before target transforms and use placement. Added grouped tests for direct and inherited stroke. Context paint, markers, non-scaling stroke, and end-to-end embedded SVG overflow allocation remain pending. Tests not executed.


L713 `<use>` ordinary-stroke regression coverage expanded (2026-12-17): nested references, target transform plus use placement ordering, and `stroke="none"` override are now represented in the existing viewport test file. Non-scaling stroke and marker extents remain explicitly unsupported by the painted-bounds path; end-to-end embedded SVG raster expansion remains pending. Go tests not executed.

L713 supported painted-bounds preflight (2026-12-17): added a context-aware subtree classifier for the existing stroke-bounds traversal. It now admits ordinary stroke on supported geometry and resolvable nested <use> references, while rejecting non-scaling stroke, markers, filters, masks, clip paths, missing targets, and reference cycles. Regressions are grouped in engine_viewport_test.go. This is eligibility groundwork only: embedded SVG overflow-visible raster allocation and runtime/browser validation remain open.

L713 embedded SVG raster expansion (2026-12-17): connected the conservative painted-bounds preflight to embedded-document raster allocation for a deliberately limited safe subset. Root overflow:visible plus a valid viewBox now expands the raster viewBox for supported geometry and ordinary stroke, while retaining the original viewport as a separate source rectangle for intrinsic image sizing and preserveAspectRatio mapping. Root transforms and unmodeled paint effects fail closed to the previous viewport behavior; differing intrinsic/viewBox ratios are supported by independent raster-density mapping. Grouped regressions cover stroke expansion, unsupported filters, and hidden overflow. Runtime tests have not been executed.
End-to-end raster regression added in image_element_test.go: an embedded SVG with root overflow:visible paints beyond its original viewBox when the referencing image also permits overflow, while pixels beyond the expanded painted extent remain transparent. The Go test suite has not been run in this environment.
L713 follow-up (2026-12-17): removed an overly restrictive eligibility condition that required the SVG intrinsic width/height ratio to equal its viewBox ratio. These are independent SVG concepts: the original intrinsic ratio continues to size the replaced image, while the expanded viewBox determines raster coordinates under the embedded-document preserveAspectRatio=none path. Added grouped tests for negative painted coordinates, nested transformed groups, and differing intrinsic/viewBox ratios. Runtime validation remains pending.
L713 sampling-alignment correction (2026-12-17): expanded raster allocation now preserves the original intrinsic viewport pixel aspect ratio even when the expanded viewBox has a different ratio. Raster pixel density is derived from the expanded bounds while the intrinsic viewport sub-rectangle remains ratio-aligned; this avoids silently changing image fitting after overflow expansion. Added Render-level regressions for intrinsic ratio 2:1 with a square viewBox and for negative x/y painted coordinates. Tests remain unexecuted.
L713 use-instance coverage (2026-12-17): added bounds regressions for a local <use> instance with x/y placement plus its own transform, and for cyclic use references. Added a Render-level embedded-SVG test proving that transformed use content paints outside the intrinsic viewBox. Cyclic or unsupported references remain fail-closed. Go tests have not been executed.
L713 symbol-instance coverage (2026-12-17): added a <use> -> <symbol> regression with a 4x4 symbol viewBox instantiated into an 8x8 use viewport, verifying that symbol viewBox scaling and use x placement contribute to expanded paint bounds. Added a Render-level pixel regression for the painted portion outside the original embedded-SVG viewBox. Runtime test execution remains pending.
L713 symbol viewport refinement (2026-12-17): added bounds tests for symbol-level preserveAspectRatio alignment (xMinYMin) and percentage width/height on the referencing <use>. These verify that the symbol's viewBox mapping honors alignment and that use viewport percentages resolve against the containing SVG viewport. Existing Render-level coverage still exercises the explicit square viewport; new alignment/percentage cases are geometry-bound regressions pending runtime execution.
L713 nested viewport refinement (2026-12-17): added nested <svg> geometry cases proving overflow="visible" extends embedded paint bounds and overflow="hidden" intersects them with the nested viewport. Added a Render-level pixel regression for a <symbol> with non-default xMinYMin preserveAspectRatio, alongside geometry coverage for percentage-sized use viewports. These tests are committed but have not been executed.
L713 viewport transform/mode coverage (2026-12-17): added nested <svg> overflow="hidden" clipping under an element transform, symbol preserveAspectRatio="none" and "xMaxYMax slice" bounds cases, and a Render-level pixel regression for percentage-sized <use> viewport dimensions. Corrected the percentage geometry expectation to account for default xMidYMid meet centering. All new regressions are committed; runtime execution is pending.
L713 alignment matrix and transformed clipping (2026-12-17): added a table-driven viewport-matrix test for all nine x/y alignment positions under both meet and slice, across wide and tall viewports. Added a Render-level nested SVG test that checks both a painted pixel inside a transformed hidden-overflow viewport and transparency immediately outside its clip. These are regression additions; Go execution is still pending.


L714 plan (2026-12-17): focus on nested <svg> viewport mapping inside referenced <symbol> instances and accumulated placement across chained local <use> references. Keep related cases grouped in engine_viewport_test.go; do not add a separate test file. Preserve conservative rejection for filters, masks, clip paths, markers, non-scaling strokes, external references, and cycles until their painted extents are modeled. Runtime validation is pending.


L714 implementation progress (2026-12-17): added two grouped regressions to `engine_viewport_test.go`: nested visible-overflow `<svg>` inside a `<symbol>` instantiated by `<use>`, and accumulated placement through chained local `<use>` references. No new test file was added. Expected bounds are asserted; Go execution, `go vet ./...`, and independent pixel comparison have not been run.


L714 follow-up: added nested SVG `overflow="hidden"` viewport clipping coverage to `engine_viewport_test.go`; retained the existing symbol/use composition case and corrected its expected extent to reflect nested mapping followed by symbol mapping and use translation. Tests remain unexecuted in this environment.


L714 continuation: `engine_viewport_test.go` now includes a regression for percentage-sized nested SVG viewports composed with `preserveAspectRatio="xMaxYMid meet"`, checking percentage x/y origin, resolved physical viewport size, scale, and alignment translation. No additional test file was created. Runtime validation remains pending.


L714 continuation: added a grouped regression for nested SVG `preserveAspectRatio="none"` with non-uniform viewBox scaling, non-zero viewBox origin, nested viewport placement, and an outer transform. This complements the percentage-sized `meet` case without creating a new test file. Execution remains pending.


L714 continuation: added a grouped regression covering nested SVG `preserveAspectRatio="xMaxYMid slice"` together with `overflow="hidden"`. It verifies clipping in physical viewport coordinates after viewBox mapping, complementing the existing `meet`, `none`, and hidden-overflow cases. Go execution remains pending.


L714 coverage update: nested `slice` + `overflow="hidden"` now has a rotated-transform regression. Bounds calculation was corrected so the physical viewport clip is intersected with viewBox-mapped child bounds in local coordinates, then the nested SVG transform is applied by its parent traversal exactly once. Runtime verification remains pending.


L714 coverage update: `<use>` now has explicit bounds regressions for referenced `<svg>` targets with percentage viewport dimensions and for use-specified width/height overriding the target viewport. The bounds implementation now applies these overrides to both `symbol` and `svg` instance viewports. Runtime test status: not run.


L714 coverage update: `<use>` instance geometry now consumes computed/cascaded x, y, width, and height values, including resolvable CSS variables, rather than attributes alone. Added a regression for inline CSS percentage geometry on a referenced SVG viewport. This closes an attribute-only gap; stylesheet-layer and variable-fallback edge cases still require broader conformance testing. Go tests remain unexecuted.


L714 coverage update: added a regression for transform composition across a referenced SVG root and `<use>` instance placement, including visible overflow beyond the referenced viewBox. This adds a targeted case to the `<use>`/nested viewport transform matrix; transform combinations with CSS transforms and non-translation affine matrices remain to be audited. Tests have not been run.


L714 continuation — invalid preserveAspectRatio fallback and nested overflow clipping (2026-12-17): added `TestNestedSVGInvalidPreserveAspectRatioUsesInitialMappingBeforeOverflowClip` in the existing `engine_viewport_test.go`. The fixture verifies that an invalid nested-SVG `preserveAspectRatio` uses initial `xMidYMid meet`, maps child geometry, and then clips the result to the physical nested viewport. Both analytical bounds and representative raster pixels are asserted. Status: authored / unverified; Go execution and independent renderer comparison remain outstanding. This is an interaction regression, not a claim that L714 or global SVG coverage is complete.


L714 continuation — CSS transform cascade integration (2026-12-17): render path transform resolution now uses `nodeTransform` for nested/root render transforms and nested viewport clipping, matching the geometry path's CSS cascade resolver. Added grouped bounds-plus-raster coverage for stylesheet, inline, important stylesheet, and presentation attribute precedence in `engine_viewport_test.go`. Status: implementation and regression authored; Go execution remains pending. `transform-origin` / `transform-box` remain unimplemented.


L714 continuation — completed a targeted audit of remaining direct XML transform reads in `engine.go`: legacy recursive geometry, clipPath resources, and mask resources now use the shared `nodeTransform` CSS cascade resolver. Added `TestCSSCascadeTransformIsSharedByLegacyGeometryAndClipPathRendering` to the existing viewport test file, asserting legacy geometry bounds and CSS-transformed clip pixels. Status: authored / unverified pending Go execution. No transform-origin / transform-box support claim.


L714 follow-up design (2026-12-17): reference-box-aware transforms are now explicitly staged. Current nodeTransform(node) lacks viewport/font/reference-box context, while geometry traversal calls nodeTransform recursively; therefore computing container bounds from inside nodeTransform would recurse. The implementation must introduce an explicit transform context and non-recursive local-bounds traversal before enabling transform-origin/transform-box. Planned semantics: fill-box/stroke-box/view-box resolution, percentage/keyword origin resolution, checked origin sandwich composition, then shared integration across rendering, geometry, clipPath, mask, use, and nested SVG. Recognition is not implementation; neither property is counted as covered yet.


L714 implementation status: `transform.go` now contains reference-box-relative `transform-origin` parsing (center/edge keywords, percentages, CSS lengths) and checked origin sandwich composition. Unit tests cover keyword order, percentages, lengths, invalid boxes, and pivot invariance. These helpers are not yet wired into rendering; `transform-origin` and `transform-box` are therefore still incomplete. Tests pending execution.


L714 implementation status (2026-12-17): `transform-box` now has reference-box selection for fill-box, stroke-box, and view-box, plus CSS content-box/border-box aliases. A non-recursive local-bounds adapter computes fill and ordinary-stroke boxes without applying the current node's transform; the transform resolver consumes these precomputed bounds. `transform-box` is admitted by the CSS property whitelist. This is infrastructure only: transform-origin/transform-box are not yet wired into raster rendering or all geometry/resource traversal paths. Tests are source-level and have not been executed.


L715 — nested SVG overflow custom-property resolution (2026-12-17): `overflow` values using CSS `var()` are now resolved at computed-value time before nested viewport clipping decisions. A missing/cyclic custom property without fallback follows inherited overflow behavior; a valid fallback is applied. Regression cases are grouped in `engine_viewport_test.go`. Status: Implemented — unverified; focused/full Go tests and reference-renderer comparison have not been run. Remaining L715 work includes CSS cascade rollback/layer edge cases, symbol/reference clipping parity, and nested viewport transform composition.


L715 — symbol/reference overflow parity (2026-12-17): grouped `<use>` regressions now compare default clipping and explicit `overflow="visible"` for referenced `<svg>` and `<symbol>` instances. Geometry bounds and raster pixels are asserted by the same table in `engine_viewport_test.go`. Status: Implemented — unverified; Go execution and reference-renderer comparison remain outstanding.


L715 CSS overflow computed-value correction (2026-12-17): `overflow` is non-inherited; explicit `inherit` follows the parent, while `unset` and invalid-at-computed-value-time `var()` resolve to the initial visible value. Regression cases distinguish hidden-parent inheritance from invalid-variable fallback. Status remains Implemented — unverified.


L715 — inline `revert-layer` cascade (2026-12-17): fixed rollback of inline unlayered author declarations to exclude unlayered stylesheet declarations too, then reveal the strongest remaining layered declaration. Added regression coverage for both layered and unlayered author rules in the existing viewport test file. Status: implemented — unverified.


L715 — important cascade-layer precedence (2026-12-17): corrected inline-vs-stylesheet winner selection to account for reversed layer order among important declarations. Added regressions proving named-layer important declarations outrank inline important declarations, while inline important declarations outrank unlayered stylesheet important declarations. Status: implemented — unverified.


L715 — custom-property cascade parity (2026-12-17): inline custom properties now use the actual unlayered author layer for both precedence and rollback. Important declarations reverse layer order; inline important loses to named-layer important but wins same-layer unlayered stylesheet important. Inline `revert-layer` excludes both inline and unlayered stylesheet custom-property declarations. Regression cases added to `engine_viewport_test.go`; status implemented — unverified.


L715 — nested and multi-stylesheet layer ordering (2026-12-17): regression cases now exercise nested child-layer order, reversed important order, `@layer first, second` statements, and stable named-layer identity/order across separate SVG `<style>` elements. Added to the existing viewport regression table; status implemented — unverified.


L715 — anonymous cascade layers (2026-12-17): added regressions for distinct anonymous layer identity, normal and important ordering, nested anonymous siblings, and unlayered inline `revert-layer` revealing anonymous-layer winners. Coverage is grouped in `engine_viewport_test.go`; status implemented — unverified.


L715 — nested `revert-layer` scope (2026-12-17): paired normal/important cases verify that rollback excludes only the winning nested sublayer and allows the sibling sublayer to participate in the cascade. Added to the existing viewport regression table; status implemented — unverified.


L715 — custom properties in `<use>` instances (2026-12-17): added cases for custom properties inherited from the `<use>` host, overridden on the referenced viewport, and consumed through nested fallback. Grouped in the existing viewport test table; status implemented — unverified.


## L715 transform reference-box follow-up (2026-12-17)

The shared transform resolver now applies the SVG default transform-origin of 0 0 relative to the active SVG view-box reference box, including non-zero viewBox origins. The CSS transform-box initial value is view-box; fill-box and stroke-box geometry traversal is only requested when explicitly selected. CSS-wide initial / unset transform-origin values use the CSS initial center, while the SVG user-agent default remains 0 0; inherited values resolve in the ancestor's custom-property environment. Invalid-at-computed-value custom-property substitutions fall back to the initial value.

Added TestNestedSVGDefaultTransformOriginUsesViewBoxOrigin to the existing engine_viewport_test.go, asserting geometry bounds and raster pixels for a nested SVG with a non-zero viewBox origin. Status: Implemented — unverified. No Go test execution or independent-renderer comparison is claimed. Remaining L715 work includes root SVG transform ordering, referenced SVG/symbol viewport and viewBox-origin parity, and clipPath/mask resource coordinate semantics.


## L716 — non-scaling stroke transform reference box (2026-12-17)

The transform resolver now treats `transform-box: stroke-box` (and its SVG `border-box` alias) as `fill-box` when the element's computed `vector-effect` is `non-scaling-stroke`. The decision is per element and uses computed style, including CSS-over-presentation-attribute precedence and explicit inheritance. The regression cases are grouped in the existing `engine_viewport_test.go`: computed-value cases plus a geometry/raster equivalence check between explicit `fill-box` and `stroke-box` with non-scaling stroke. Source-level implementation is committed; Go execution and independent browser/WPT comparison remain pending. This tracks the browser/WPT behavior documented in CSSWG issue 9640; keep the interoperability basis explicit because the published CSS Transforms Level 1 reference-box section does not itself spell out this interaction.


## L717 — SVG element transform / viewBox ordering (2026-12-17)

Added `TestSVGElementTransformIsOutsideViewBoxMapping` to the existing `engine_viewport_test.go`. The test asserts that `transform` on both outermost and nested `svg` is applied outside the viewBox mapping, using a non-zero viewBox origin and a 2x viewport scale. This follows SVG 2 Coordinate Systems §8.6, which states that transform on `svg` is applied as if the element had a parent carrying that transform, and that the viewBox establishes a second coordinate system for descendants. Source and fixture committed; no Go test or independent renderer result is claimed yet.


## L718 — referenced SVG/symbol viewport raster parity (2026-12-17)

Added `TestUseReferencedViewportRasterMappingParity` to the existing `engine_viewport_test.go`. It renders both a `<svg>` and a `<symbol>` target through `<use>`, with a non-zero viewBox origin and a 2:1 instance viewport, and checks actual pixels for `xMidYMid meet`, `none`, and `xMidYMid slice`. This complements existing geometry-bound coverage for referenced SVG transforms, viewport dimension overrides, and alignment. The fixture is authored but not executed; no Go test pass or browser/WPT parity is claimed. Normative basis: SVG 2 Document Structure §5.5 and §5.5.2, including viewport-only width/height overrides and the viewBox mapping rules.

## L719 — clipPath and mixed mask coordinate systems (2026-12-17)

Added two raster-level regression tests to the existing `engine_viewport_test.go`:

- `TestClipPathObjectBoundingBoxTransformRasterMapping` checks `clipPathUnits="objectBoundingBox"` with a local `clipPath transform`, ensuring the object-bounding-box supplemental mapping is applied before the local clipPath transform. The fixture checks both visible and clipped pixels. This ordering is also corroborated by WebKit's fix for transformed object-bounding-box clip paths (WebKit changeset 83bf26; regression fixture `transformed-clip.svg`).
- `TestMaskUserSpaceRegionWithObjectBoundingBoxContent` checks the independent coordinate systems of `maskUnits="userSpaceOnUse"` and `maskContentUnits="objectBoundingBox"`, including the mask region and actual content raster bounds.

These tests extend existing clipPath/mask implementation paths without adding new test files. They are authored and committed but not executed; no Go test pass or browser/WPT parity is claimed. Normative basis: SVG 2 Coordinate Systems §8.11 and the `clipPathUnits`, `maskUnits`, and `maskContentUnits` definitions.

## L720 — inverse mask units and combined clipping (2026-12-17)

Added two raster-level regressions to `engine_viewport_test.go`:

- `TestMaskObjectBoundingBoxRegionWithUserSpaceContent` reverses the mixed-unit pairing from L719: the mask region uses `maskUnits="objectBoundingBox"`, while its content uses `maskContentUnits="userSpaceOnUse"`. It checks the mapped region and transparent pixels outside it.
- `TestClipPathAndMaskCoordinateSystemsIntersect` applies a user-space clipPath and an object-bounding-box mask region to the same target, with user-space mask content. It verifies that the final visible pixels are the intersection of both effects.

The cases exercise the existing mask and clipPath rendering paths without splitting tests into new files. They are committed but not executed; no Go test pass or browser/WPT parity is claimed. Remaining L720 work includes transformed targets, mask transform interactions, and nested clipPath references.

## L721 — transformed mask content and nested clipPath references (2026-12-17)

Added grouped raster regressions to the existing `engine_viewport_test.go`:

- `TestMaskTransformMapsContentWithinTransformedTargetRegion` checks that a mask transform moves mask content independently of its user-space region, both with and without a transform on the masked target. Visible and transparent pixel assertions guard against accidentally moving or widening the mask region.
- `TestNestedClipPathReferencesIntersectAndRejectCycles` checks that a clip-path on geometry inside an outer clipPath intersects with the outer clip, and that a cyclic clip reference deterministically fails closed.

The current renderer already composes the mask transform into the mask-content matrix and recursively renders clip-paths on clip geometry; this slice adds end-to-end evidence for those paths rather than claiming a new source-level behavior change. Status: Implemented — unverified. Tests have been authored but not executed; independent renderer comparison remains outstanding. This does not complete mask/clipPath conformance or establish a global SVG coverage percentage.


## L722 — transformed clipPath composition (2026-12-17)

Added two grouped raster regressions to the existing `engine_viewport_test.go`:

- `TestObjectBoundingBoxClipPathComposesTargetTranslationAndScale` checks objectBoundingBox clip mapping on a target with composed translation and non-uniform scale. The sample points distinguish the transformed clip interior from all four sides outside the expected region.
- `TestNestedClipPathTransformComposesBeforeIntersection` checks that a transform on a nested clipPath is included before intersecting the nested and outer clip regions.

Status: authored / unverified. No local Go test execution or independent SVG renderer comparison is available in this workflow. These cases add targeted evidence only; they do not establish complete clipPath conformance or justify a global SVG protocol coverage percentage. Next audit: transformed mask region/content pairings under rotation/shear and temporary-surface cleanup on reference failure paths, retaining tests in the existing owning files.

## L723 — affine mask-region coverage (2026-12-17)

Added `TestMaskRegionDoesNotWidenUnderRotatedOrShearedTarget` to the existing `engine_viewport_test.go`. Its table-driven fixtures exercise a rotated target and a skewed target, checking visible mask content and transparent samples outside the transformed mask region. This specifically guards against using an axis-aligned raster bound as the effective mask clip.

Status: authored / unverified. The tests have not been executed in this workflow and do not establish full mask conformance. Follow-up: independently vary `maskUnits` and `maskContentUnits` with objectBoundingBox, then inspect temporary-surface cleanup on descendant errors.


L723 follow-up: added `TestMaskUnitsAndContentUnitsUseIndependentCoordinateSystems` to `engine_viewport_test.go`. It tests both mixed coordinate-system directions: user-space mask region with objectBoundingBox content, and objectBoundingBox region with user-space content. Expected inside/outside samples verify the first half of the target is revealed and the second half remains transparent. Status remains authored / unverified.


## L724 — mask temporary-surface failure cleanup (2026-12-17)

Added `TestMaskTemporarySurfacesReleasedWhenDescendantRenderingFails` to the existing `engine_viewport_test.go`. The test forces an unsupported element inside mask content, checks the expected error, then verifies `temporarySurfaceBudget.usedPixels` is zero. This directly guards deferred release of both temporary mask surfaces on descendant-render failure.

Status: authored / unverified. It does not imply exhaustive resource lifecycle coverage; nested reference unwinding and filter/mask interactions remain to be tested.


## L725 — nested mask reference-stack error unwinding (2026-12-17)

Added `TestNestedMaskReferenceStackUnwindsAfterDescendantFailure` to `engine_viewport_test.go`. It exercises a self-referential nested mask followed by a deliberately unsupported mask descendant, then asserts that the mask reference stack and temporary-surface pixel budget are both fully restored.

Status: authored / unverified. This covers one nested error path only; it does not establish all cross-kind reference-depth or resource-cleanup cases.


## L726 — Filter + Mask SourceGraphic ordering (2026-12-17)

Added `TestSVGFilterSourceGraphicOutsideMaskRegionCanContributeInside` in `filter_test.go`. A source rectangle begins outside the mask region, then `feOffset` moves its SourceGraphic contribution into the region. The test checks that the moved pixel survives the mask, the original source position remains transparent, and output outside the mask region is clipped.

Status: authored / unverified. This is a focused ordering fixture, not proof of all Filter/Mask interactions.


## L727 — GaussianBlur + Mask boundary interaction (2026-12-17)

Added `TestSVGFilterGaussianBlurContributionCrossesMaskRegionBoundary` in `filter_test.go`. The test checks that blur energy from source pixels outside the mask region can contribute partially inside the region, while the final output remains clipped outside the mask region.

Status: authored / unverified. One boundary configuration only; filter primitive subregions, mask luminance mode, and transformed coordinate systems still require separate coverage.


## L728 — Mask type semantics after Filter (2026-12-17)

Added `TestSVGFilterOutputRespectsMaskTypeAlphaVersusLuminance` in `filter_test.go`. The fixture distinguishes alpha coverage from luminance-derived coverage using identical mid-gray mask content and opaque Filter output. This adds an interaction check, not broad proof of all color spaces or mask compositing cases.

Status: authored / unverified.


## L729 — luminance channel-weight regression (2026-12-17)

Added `TestLuminanceMaskUsesLinearRGBChannelWeights` in the existing `mask_test.go`. The fixture checks red/green/blue luminance alpha against linear-light Rec. 709 weights. This supplements the existing mid-gray and mask-alpha composition cases; it is authored but unverified and does not change the module's acceptance status.


## L730 — mask-type initial keyword

The renderer now maps an explicit `mask-type: initial` declaration to the property's initial value, `luminance`. Added `TestSVGMaskTypeInitialUsesLuminance` alongside existing Mask type cascade tests. Status: authored / unverified; this is a narrow CSS-wide-keyword case and does not establish full CSS cascade coverage for Mask properties.


## L731 — computed Mask type inheritance

The computed style now carries `mask-type` through ancestors and resolves `inherit` / `unset` to the parent value and `initial` to `luminance`. Mask compositing reads the computed value rather than a raw attribute. A consolidated regression covers inherited, inherit, unset, and initial behavior. Status: authored / unverified; no coverage percentage change claimed.


## L732 — ClipPath inherited resource style

ClipPath rendering now resolves its initial computed style through the resource node's DOM ancestor chain. Added a Render-level regression for inherited `clip-rule: evenodd` from `defs`, asserting both painted ring and transparent hole pixels. Status: authored / unverified; no protocol coverage percentage change claimed.


## L733 — Marker and Pattern inherited resource style

Added two end-to-end regressions: Marker child geometry inherits `fill: red` from its containing `defs`; Pattern tile geometry inherits `fill: blue` from its containing `defs`. Source audit confirmed the current implementations already propagate ancestor style through the resource boundary, so no redundant runtime modification was made. Status: authored / unverified; no coverage percentage change claimed.


## L734 — Pattern transform CSS-wide keyword handling

Pattern inline `transform: initial` and `transform: unset` now reset the effective transform to `none`, overriding `patternTransform`. Invalid/empty inline transform declarations fall back to the presentation attribute. Added raster-equivalence coverage in the existing Pattern test suite. `revert` and `revert-layer` remain approximated as `none`; stylesheet-level transform cascade and explicit `inherit` are not claimed complete. Status: authored / unverified; no protocol coverage percentage change claimed.


## L735 — Pattern transform stylesheet cascade

Added shared cascade resolution for Pattern transforms, including stylesheet declarations, inline priority, explicit `inherit`, and the distinct CSS versus SVG transform grammars. Added grouped regressions for stylesheet override, important stylesheet precedence, and inherited transform. Invalid winning CSS values currently fall back to the presentation hint; complete lower-candidate re-selection is not claimed. Status: authored / unverified; no protocol coverage percentage change claimed.


## L736 — Mask type stylesheet cascade (2026-12-17)

Added a grouped table-driven regression to the existing `mask_test.go` for `mask-type` author stylesheet behavior. It covers a direct stylesheet declaration, inheritance from `defs`, `!important` overriding a normal inline declaration, `initial` resetting an inherited value, and `unset` inheriting the ancestor value. The cases use opaque black mask content so alpha versus luminance produces an unambiguous raster oracle.

Status: authored / unverified. The existing computed-style path already uses the shared property cascade; this slice adds protocol-level evidence rather than a production-code change. Run the focused Mask tests and compare representative cases with an independent SVG renderer before accepting the behavior. No global coverage percentage is claimed.


## L737 — Use shadow-tree inherited fill cascade (2026-12-17)

Added `TestUseShadowTreeInheritsHostFillCascade` to the existing `use_test.go`. The grouped rendered-pixel cases cover inherited fill from a Use presentation attribute, inline style, and author stylesheet; `!important` stylesheet precedence over normal inline style; and an explicit fill on referenced child geometry overriding the host's inherited value. The fixture also checks that pixels outside the Use viewport remain transparent.

Status: authored / unverified. This is a targeted shadow-tree style regression, not complete Use conformance. Verify referenced-definition ancestor-style isolation separately where a normative fixture can distinguish it. Focused/full Go tests and independent renderer comparison remain required.


## L738 — Use shadow-tree definition-ancestor style isolation (2026-12-17)

Added `TestUseShadowTreeDoesNotInheritReferencedDOMAncestorStyle` to the existing `use_test.go`. It distinguishes the referenced definition's original ancestor style from the instance tree: a `fill` on the source `defs` must not leak into the Use instance, an explicit fill on the Use host must win, and inheritance from the Use element's actual parent must still reach the instance. Raster pixels and the exterior transparent region are asserted.

Status: authored / unverified. Confirm the expected behavior against the selected SVG 2 shadow-tree model and an independent renderer before treating this as accepted conformance. No global coverage percentage is claimed.


## L739 — Nested Use shadow-tree style inheritance (2026-12-17)

Added `TestNestedUseShadowTreeStyleInheritance` to the existing `use_test.go`. The table-driven Render fixture covers inherited fill from an outer Use host into a nested Use instance, an inner Use declaration overriding the outer inherited value, and referenced leaf geometry overriding both hosts. It also checks that the outer instance does not paint outside its expected region.

Status: authored / unverified. This targeted nested-instance cascade check does not establish complete nested Use behavior (cycles, event retargeting, selector matching, and all resource types remain separate coverage areas).


## L740 — Use shadow-tree custom property inheritance (2026-12-17)

Added `TestUseShadowTreeInheritsHostCustomProperties` to the existing `use_test.go`. The grouped raster matrix covers custom properties declared inline on the Use host, supplied by an author stylesheet matching the Use host, and inherited by the Use host from its actual parent. The referenced symbol child consumes the value through `fill: var(--instance-paint)`; assertions verify the resulting pixel and transparent area outside the instance.

Status: authored / unverified. This does not claim complete CSS custom-property support (registration, cycles, invalid-at-computed-value handling, and all nested fallback scopes remain separate cases).


## L741 — Nested Use custom-property scope and fallback (2026-12-17)

Added `TestNestedUseCustomPropertyScopeAndVarFallback` to `use_test.go`. The grouped cases cover outer-host custom-property inheritance into a nested Use, nearer inner-host override, missing-variable fallback, cyclic-variable fallback, and isolation from a custom property declared only on the referenced definition's original `defs` ancestor. Rendered pixels and the outside-instance transparent region are asserted.

Status: authored / unverified. The test matrix is a focused scope check; CSS custom-property registration and the full cascade/invalidation model remain outside this slice.


## L742 — Invalid-at-computed-value custom property cascade (2026-12-17)

Added `TestCSSVariableInvalidAtComputedValueDoesNotRevealLowerCascade` to the existing `use_test.go`. The rendered-pixel matrix checks that a winning inline or stylesheet declaration that fails `var()` substitution computes as `unset` (inheritance for `fill`) rather than revealing a lower-priority presentation attribute or normal inline declaration. It also covers an invalid `!important` stylesheet declaration, initial inherited fill, a valid var() fallback, and a cyclic variable without fallback.

Source audit: `styleProperty` selects the cascade winner before `styleFor` performs custom-property substitution; failed substitution is mapped to `unset` for `fill`. This is the intended invalid-at-computed-value behavior for this inherited property. Status: authored / unverified; runtime tests and independent renderer comparison remain outstanding.


## L743 — Custom-property computed values across paint properties (2026-12-17)

Extended the invalid-at-computed-value matrix across paint-related properties. `paint_test.go` now checks invalid `var()` declarations for inherited `stroke` and `color`, including stylesheet, inline, and important cascade winners; it also checks valid inherited custom-property and var() fallback values for `color`. `gradient_test.go` checks that invalid winning `stop-color` computes to its non-inherited initial black rather than exposing a lower-priority presentation attribute, and that a valid fallback resolves normally.

A runtime gap was found and fixed in `engine.go`: `styleFor` now resolves CSS custom properties for `color` and maps failed substitution to `unset`, matching its inherited semantics and the existing shared paint-property path. Commits: `af369b4` (runtime), `1ee268c` (stroke tests), `71a39ef` (gradient tests), `915ee07` (color tests). Status: authored / unverified; Go execution and independent renderer comparison remain outstanding.


## L744 — Gradient stop-opacity and Marker custom-property resolution (2026-12-17)

Updated `gradient.go`: `computedGradientStopOpacity` now resolves `var()` before interpreting CSS-wide keywords. A winning declaration invalid after substitution computes as `unset`, so non-inherited `stop-opacity` uses its initial value 1 rather than revealing a presentation attribute. Added grouped render comparisons in `gradient_test.go` for invalid values and valid fallbacks.

Added `TestMarkerPropertiesResolveCustomProperties` to the existing `marker_test.go`, covering inherited custom-property lookup, a valid `var()` fallback, and an invalid winning marker reference. Marker resolution already used the shared custom-property resolver; this increment adds focused evidence without a redundant runtime change.

Runtime commit: `0d18b6d`; tests: `b5de4cd` (Gradient), `0c24de2` (Marker). Status: authored / unverified.


## L745 — Gradient stop-color custom-property computed values (2026-12-17)

Fixed `computedGradientStopColor` and its precision-preserving `computedGradientStopRGBA` path in `gradient.go` to perform custom-property substitution before interpreting `currentColor` and CSS-wide keywords. This closes a gap where `stop-color: var(--token)` resolving to `currentColor` was not handled by the precision path. Invalid winning substitutions now compute to the non-inherited initial opaque black instead of exposing a presentation attribute. Added `TestGradientStopColorCustomPropertyCurrentColorAndInvalidValue` to the existing `gradient_test.go`, covering direct custom-property resolution to currentColor, fallback to currentColor, and invalid-value initial behavior.

Runtime commit: `ea2d23f`; test commit: `ee7a48a`. Status: authored / unverified; no local Go test execution or independent renderer comparison.


## L746 — Marker and Pattern currentColor resource contexts (2026-12-17)

Added grouped render regressions to existing `marker_test.go` and `pattern_test.go`. Marker coverage verifies that resource children resolve `currentColor` from the Marker computed `color`, that custom properties inherited from the resource ancestor feed `color: var()`, and that an invalid local variable declaration inherits the resource ancestor's color rather than the referencing host's color. Pattern coverage exercises the same inherited custom-property and invalid-variable behavior for pattern content.

The source audit confirms Marker rendering constructs its resource context from the Marker tree and transfers context paint separately; Pattern content is built from the Pattern's computed style. No runtime change was needed in these two paths. Commits: `de88f91` (Marker tests), `f3f72f8` and `dd4ae0f` (Pattern tests).


## L747 — Mask currentColor resource context (2026-12-17)

Added `TestMaskCurrentColorUsesResourceCustomPropertyContext` to the existing `mask_test.go`. The luminance-mask render matrix verifies that Mask content's `currentColor` comes from the Mask resource's computed `color`, including a custom property inherited from the resource ancestor. It also verifies that an invalid local `color: var()` inherits the resource ancestor color and does not use the masked host's color.

Source audit: Mask rendering obtains `maskStyle` through `inheritedSVGStyleForNode(maskNode)` and passes it to child rendering; no host-color fallback was added in this path. No runtime change was required. Test commit: `c8b068d`. Status: authored / unverified.


## L753 — Gradient stop template shadow-tree inheritance (2026-12-17)

`gradient.go` now retains source stop nodes across `href` template inheritance and recomputes their computed colors/opacities in the derived Gradient's host style context. Custom-property resolution is bounded at the source template root, then falls back to the derived paint-server host and its existing outer Use fallback scopes. This avoids reusing stop colors precomputed against the original template's ancestor styles.

`gradient_test.go` adds a base → middle → derived template Render regression for host-specific `currentColor`, nested `var()` fallback and `stop-opacity`, plus a CSS `stop-color: unset` initial-value regression.

Status: authored / unverified. Dedicated nested Use host-boundary fixtures, focused/full Go test execution and independent-renderer comparison remain outstanding. SVG 2 paint-server template semantics are the target for this slice; this does not claim complete paint-server shadow-tree conformance or a global coverage percentage.


## L754 — Gradient styles in nested Use shadow trees (2026-12-17)

SVG 2 defines Use instances as shadow trees whose elements inherit from the Use host, while paint-server templates use a corresponding shadow tree hosted by the referencing paint server. A Gradient defined inside a referenced subtree therefore needs a computed style context per Use instance; a document-global precomputed Gradient map is insufficient when different instances supply different inherited values.

Added svgStyleForUseInstanceNode and a style-aware Gradient parser path. When rendering a Use instance, the engine now builds an instance-local Gradient overlay from Gradient definitions in that referenced subtree, using the Use host's computed style and existing custom-property fallback scopes. Only external Gradient templates reachable through local href references are included as parser fallbacks, so unrelated document paint servers are not accidentally reparsed or rebound to the current Use host. The overlay is passed only into that instance's recursive render, preventing sibling instances from sharing host-dependent stop colors.

Gradient stop explicit inherit now crosses the template-source boundary to the derived Gradient host for stop-color and stop-opacity. External paint servers remain in their original definition context and do not inherit from the element that references them.

Added grouped Render regressions to use_test.go:
- two instances of one symbol independently resolve currentColor;
- each instance resolves its own custom property;
- nested Use picks the nearest host's color/custom-property scope;
- explicit stop-color/stop-opacity inherit resolves against the derived Gradient host;
- a Gradient defined outside the referenced subtree does not inherit the Use host's color or custom properties.

Status: production changes and regression cases authored / unverified. Focused/full Go tests, vet, and independent browser comparison remain acceptance requirements. This slice does not claim complete SVG 2 Use/paint-server shadow-tree conformance or a global coverage percentage.

Next L755: audit Gradient definitions referenced from nested Use instances when the paint server itself is outside the referenced subtree, including definition-ancestor isolation, duplicate-ID resolution, nested viewport percentages, and per-instance fallback behavior. Keep related cases in gradient_test.go and use_test.go; avoid new test files.


## L755 — External Gradient resources in Use viewports (2026-12-17)

The L754 instance-local Gradient overlay previously reparsed external templates reachable through local Gradient href chains, but did not include an external Gradient referenced directly by a descendant's fill or stroke. Such resources could therefore keep document-level userSpaceOnUse percentage coordinates even when referenced inside a symbol/svg viewport.

Extended gradientTemplateFallbackNodes to collect external Gradient references from computed fill/stroke values as well as href template chains. The style-aware parser includes these referenced external resources in the instance overlay, while their computed style continues to come from their original definition ancestry (they are not reparented to the Use host). This permits per-instance viewport coordinate resolution without leaking Use-host color or custom properties into external definitions.

The Use renderer now derives the percentage-resolution viewport from a referenced symbol/svg viewBox when present, and uses that viewport when rebuilding the instance Gradient overlay. Added a grouped Render regression to use_test.go for an external userSpaceOnUse Gradient referenced by a symbol with a viewBox different from the outer SVG viewport.

Status: implementation and regression authored / unverified. Focused/full Go tests, vet, and independent browser comparison remain required. This slice addresses directly referenced external linear/radial Gradients and viewBox percentage coordinates; nested svg viewport chains, duplicate-ID edge cases and more complex href fallback combinations remain open. No global SVG coverage percentage is claimed.

Next L756: cover external Gradient references through CSS stylesheets and nested SVG viewports, then audit duplicate IDs and href template fallback chains under multiple Use instances. Keep tests grouped in gradient_test.go and use_test.go; do not add one-off files.


## L756 — Stylesheet paint-server references in Use instances (2026-12-17)

Confirmed that the existing styleProperty cascade resolves stylesheet declarations, inline declarations, and presentation hints. The L755 external-resource collector already queried fill and stroke through this cascade, but this behavior lacked a focused regression proving that a stylesheet-only URL reference is included in the Use instance's Gradient overlay.

Added TestUseExternalGradientReferencedByStylesheet to use_test.go. It references an externally defined linearGradient only through a class rule in a style element and checks rendered endpoint colors from the Use instance.

Status: regression authored / unverified. No production code change was needed for stylesheet-only url() references because the existing styleProperty path already exposes the winning cascaded value. Nested svg viewport chains, duplicate-ID edge cases, CSS paint fallback tokens, and multi-instance template chains remain open. No global SVG coverage percentage is claimed.

Next L757: handle nested svg viewport chains for userSpaceOnUse percentage coordinates, and cover CSS paint-server fallback syntax (url(#id) followed by a fallback paint) through stylesheet and inline declarations. Keep tests grouped in use_test.go and gradient_test.go.


## L757 — Nested SVG viewport Gradients and SVG2 paint fallbacks (2026-12-17)

The Use-scoped external Gradient collector now recognizes a local url(#id) paint-server reference even when a valid SVG2 fallback paint follows it (for example, url(#id) blue). The collector validates the complete paint value with parseSVGPaintReference while extracting the local fragment, rather than relying on parseGradientReference's URL-only form. This allows stylesheet and inline declarations with paint fallbacks to bring the referenced external Gradient into the instance overlay.

Nested SVG rendering now rebuilds its Gradient scope against the nested SVG's own viewport dimensions. It uses gradientTemplateFallbackNodes and the style-aware parser with the nested SVG's computed style as the parent context, so external paint servers referenced by nested descendants are included without reparenting their definition styles.

Added grouped Render regressions in use_test.go:
- TestUseExternalGradientReferencedWithPaintFallback covers stylesheet and inline url() fallback declarations.
- TestUseExternalGradientPercentagesResolveInNestedSVGViewport covers an external userSpaceOnUse Gradient referenced below a nested svg whose viewport differs from its enclosing symbol viewBox.

Status: implementation and tests authored / unverified. Full Go tests, vet, and browser pixel comparisons remain outstanding. The tests do not establish complete nested viewport behavior for every viewBox/preserveAspectRatio combination, duplicate-ID selection, or complex multi-level href chains. No global SVG coverage percentage is claimed.

Next L758: audit nested SVG viewBox transforms and preserveAspectRatio interactions with external Gradient coordinates; add duplicate-ID and multi-instance Gradient href chain regressions. Keep related cases in use_test.go and gradient_test.go.


## L758 — Nested viewport transforms, duplicate IDs, and shared Gradient templates (2026-12-17)

Added three grouped Render regressions to the existing `use_test.go`:
- nested SVG `viewBox` + `preserveAspectRatio` mapping for external `userSpaceOnUse` Gradient coordinates (`meet`, `slice`, `none`);
- two Use instances sharing an external derived → middle → base Gradient href chain;
- final duplicate-ID target shadowing an earlier external Gradient, with SVG2 URL fallback paint.

Status: authored / unverified. Source audit only; no Go execution, vet, or independent browser pixel comparison was performed. The duplicate-ID fixture exercises deterministic handling of malformed duplicate IDs, not normative validity. No global SVG coverage percentage is claimed.

Next L759: execute focused tests and address failures; then cover `gradientTransform` composition with nested `viewBox` / `preserveAspectRatio` and deeper nested SVG viewport chains. Keep tests in existing `use_test.go` and `gradient_test.go`.


## L759 — Gradient transform and nested viewport mapping (2026-12-17)

Coverage increment: grouped Render equivalence test in `use_test.go` checks that a translated external `userSpaceOnUse` Gradient is pixel-identical to its endpoint-translated equivalent inside a nested SVG viewBox instantiated by `use`. The test covers `preserveAspectRatio` `meet`, `slice`, and `none` modes and compares the complete RGBA pixel buffers.

Classification: implementation path already composes Gradient transform before the accumulated viewport CTM; this is a regression-coverage addition, not a newly implemented SVG feature. Test status is **authored / unverified**. Do not count this as independently accepted conformance until focused Go execution and browser/reference-renderer comparison pass.


## L760 — External Gradient href chains in nested SVG viewports (2026-12-17)

Added a grouped Render equivalence regression in `use_test.go` for an external base → middle → derived linearGradient href chain consumed inside a referenced symbol and two nested SVG viewports. The base template defines percentage `userSpaceOnUse` coordinates and `gradientTransform`; both attributes must survive multi-level href inheritance while the external Gradient scope is rebuilt against the innermost viewport. The test compares the complete RGBA output with an equivalent chain declared directly in that innermost viewport.

Status: authored / unverified. No Go test, vet, or independent browser comparison is claimed. Next L761: cover a local transform override on the derived template under the same nested viewport chain and verify sibling viewport scopes do not leak. Keep cases in existing `use_test.go` and `gradient_test.go`; no new test file.


## L761 — Derived Gradient transform override inside nested Use viewports (2026-12-17)

Extended the L760 grouped Render regression in the existing `use_test.go` to cover both inherited and locally overridden `gradientTransform` values on the final href-derived Gradient. The override replaces the base template transform while the complete three-level href chain remains scoped to the innermost nested SVG viewport. Each case compares the external-resource rendering against the equivalent local-definition rendering using complete RGBA buffers.

Status: test authored / unverified. No Go test, vet, or independent browser comparison is claimed. Next: add sibling nested SVG viewport isolation coverage, especially ensuring that rebuilding one nested viewport's external Gradient scope does not affect a sibling using different viewBox dimensions. Keep tests grouped in `use_test.go` and `gradient_test.go`.


## L762 — External Gradient scope isolation across sibling viewports (2026-12-17)

Added a grouped Render equivalence regression to the existing `use_test.go`. A single external `userSpaceOnUse` Gradient is referenced from two sibling nested SVG elements with different viewBox dimensions. The test compares this external-resource case with equivalent, uniquely identified local Gradient definitions in each sibling viewport. Full RGBA buffer equality checks that each sibling resolves percentage coordinates against its own viewport and that rebuilding one nested scope does not leak into the other.

Status: test authored / unverified. No Go test, vet, or independent browser comparison is claimed. Next: audit nested SVG viewport restoration after malformed/unsupported dimensions and add a failure-path sibling regression without introducing another test file. Keep related cases in `use_test.go` and `gradient_test.go`.


## L763 — Nested SVG viewport restoration after transform failure (2026-12-17)

Added a focused regression in the existing `engine_viewport_test.go`. It initializes a non-default viewport size and origin, enters a nested SVG with a valid viewBox, and forces transform parsing to fail after the nested viewport scope has been pushed. The test asserts the returned error remains `ErrUnsupportedTransform` and that width, height, and both origin coordinates are restored exactly. This targets the deferred scope-unwind path that sibling viewport rendering depends on.

Status: test authored / unverified. No Go test, vet, or independent renderer comparison is claimed. Next L764: exercise a valid sibling after a failed nested SVG using the same render budget and compare its result with a fresh-budget baseline; then cover malformed viewBox failures, which occur before viewport entry. Keep viewport cases grouped in `engine_viewport_test.go` and Gradient/Use cases in their existing files.


## L764 — Sibling viewport rendering after a failed nested SVG (2026-12-17)

Extended the existing `engine_viewport_test.go` group with a recovery regression. The test first renders a nested SVG whose transform is malformed and expects `ErrUnsupportedTransform`; it then renders a valid sibling nested SVG using the same destination and resource budget. The sibling's complete pixel buffer is compared with an otherwise identical render using a fresh budget. This verifies not only restoration of viewport width/height/origin but also that the restored context is usable by subsequent sibling traversal.

Status: test authored / unverified. No Go test, vet, or independent renderer comparison is claimed. Next L765: cover malformed viewBox parsing before viewport entry and assert that it leaves the active viewport untouched; then audit zero-sized viewBox sibling behavior. Keep these cases in `engine_viewport_test.go`.


## L765 — Malformed nested viewBox preserves the caller viewport (2026-12-17)

Added a focused case to `engine_viewport_test.go` for a nested SVG whose viewBox has an invalid component count. The renderer returns the parse error before pushing the nested viewport frame; the regression asserts that the caller's viewport width, height, and origin remain unchanged. Together with L763–L764 this covers both early parse failure and failure after viewport entry, plus successful sibling recovery.

Status: test authored / unverified. No Go test, vet, or independent renderer comparison is claimed. Next L766: verify that a zero-extent viewBox suppresses only its own nested SVG and that a following sibling still renders using the original viewport context. Keep the cases grouped in `engine_viewport_test.go`.


## L766 — Zero-extent nested viewBox and following sibling (2026-12-17)

Added a Render-level regression in `engine_viewport_test.go`. The first nested SVG has a zero-width viewBox and contains a red rectangle; it must produce no pixels. A second sibling nested SVG with a valid viewBox follows it and must still paint an opaque blue region. This verifies the zero-extent non-rendering rule and guards against accidental viewport/context contamination across siblings.

Status: test authored / unverified. No Go test, vet, or independent renderer comparison is claimed. Next L767: add the negative-extent viewBox case (which is treated as absent rather than as zero extent) and verify the nested SVG's content uses the expected unviewBoxed viewport mapping. Keep cases grouped in `engine_viewport_test.go`.

## L767 — Negative-extent nested viewBox falls back to the physical viewport (2026-12-17)

Audited `parseViewBox` and `nestedSVGViewportMatrix`: this renderer already treats a negative width or height as an absent viewBox (without a parse error), while zero extents remain present and suppress rendering. Added `TestParseViewBoxNegativeExtentIsAbsent` to the existing `viewbox_parser_test.go` for both negative-width and negative-height forms. Added `TestNegativeExtentNestedSVGViewBoxUsesViewportCoordinates` to `engine_viewport_test.go`, comparing each negative-extent nested SVG against the same SVG with no viewBox and checking that its content still paints in the physical nested viewport.

This is a regression-coverage addition; no production code change was needed. It explicitly distinguishes negative extents from zero extents and guards against accidentally treating both as non-rendering.

Status: tests authored / unverified. No Go test, vet, or independent browser comparison is claimed. No global SVG coverage percentage is claimed. Next L768: cover nested SVG viewport scope across three or more levels, including non-zero viewBox origins, and verify that each child percentage basis is restored correctly when traversal returns to its parent and then enters a sibling. Keep all related cases grouped in `engine_viewport_test.go`.

## L768 — Three-level nested SVG viewport percentage scopes (2026-12-17)

Added `TestThreeLevelNestedSVGViewBoxPercentageScopesRestoreForSiblings` to the existing `engine_viewport_test.go`. The fixture exercises three nested SVG viewport levels, non-zero viewBox origins, percentage-based nested viewport dimensions, and a later sibling whose percentage geometry must resolve using the enclosing SVG's restored viewport rather than a descendant's viewport.

The test checks representative pixels inside and outside the deepest nested viewport and the outer-scope sibling. No production code change was made in this increment.

Status: test authored / unverified. No Go test, vet, or independent browser comparison is claimed. No global SVG coverage percentage is claimed. Next L769: strengthen three-level scope coverage with sibling transitions at both the middle and outer levels, and compare the resulting render against isolated reference fixtures to catch viewport leakage across multiple return boundaries. Keep related cases grouped in `engine_viewport_test.go`.

## L769 — Nested viewport restoration at middle and outer sibling boundaries (2026-12-17)

Added `TestNestedSVGViewportScopesRestoreAtMiddleAndOuterSiblingBoundaries` to `engine_viewport_test.go`. The test creates a three-level nested SVG hierarchy with non-zero viewBox origins and percentage geometry. It checks a middle-level sibling after the deepest SVG returns, then an outer-level sibling after the middle SVG returns. Each sibling is compared at representative pixels against an isolated render with the preceding nested branch removed, guarding against viewport-basis leakage across both return boundaries.

No production code change was made in this increment.

Status: test authored / unverified. No Go test, vet, or independent browser comparison is claimed. No global SVG coverage percentage is claimed. Next L770: add integration regressions combining nested SVG viewport scopes with `use` references and gradient coordinate systems, ensuring referenced content resolves percentages and gradient units against the correct active viewport. Keep related regression cases grouped in existing test files.


## L770 — Nested viewport and paint-server integration

Added a consolidated rendered-output regression for a root-defined `userSpaceOnUse` gradient with percentage coordinates consumed by a `<use>` instance inside a nested SVG viewport, followed by a root-level sibling use. The test compares each region with an isolated render to detect incorrect active-viewport resolution and viewport-scope leakage after nested traversal.

Assessment: Implemented — unverified (test authored; execution and independent-renderer comparison pending). This strengthens the coordinate-system, reusable-content, and gradient interaction evidence; it does not establish full conformance for any of those modules or a global coverage percentage.


## L781 — Nested Use percentage dimensions and containing viewport (2026-12-17)

Added a grouped regression in `use_test.go` for two instances of the same referenced SVG: a nested instance uses 50% × 50% against an 80 × 40 nested viewBox (40 × 20 result), while a root-level instance uses the same percentages against the 200 × 100 root viewport (100 × 50 result). The test checks geometry bounds for both contexts and compares raster output with equivalent explicit dimensions.

Status: authored / unverified. No Go test, vet, or independent renderer comparison is claimed. This is a targeted Use/viewport interaction slice, not complete Use conformance and not a global coverage percentage. Next L782: nested Use-to-Use chains with percentage dimensions, resolving the inner instance against the referenced SVG's own viewport. Keep tests in `use_test.go`.


## L782 — Nested Use chain percentage basis (2026-12-17)

Added a grouped `use_test.go` Render regression for an outer referenced SVG containing an inner Use with 50% × 50% dimensions. Two outer instances use different physical sizes while retaining the same 100 × 50 viewBox; the percentage-sized inner instance must match an explicit 50 × 25 instance in both. Status: authored / unverified. No Go test, vet, or independent renderer comparison is claimed. Next L783: three-level Use chains with an intervening nested SVG viewport and sibling-scope restoration.


## SVG protocol coverage — L783 (2026-12-17)

Added `TestThreeLevelUseChainRestoresReferencedViewportForSibling` to the existing `use_test.go`. The fixture exercises a three-level Use reference chain, percentage viewport dimensions resolved at each referenced SVG's viewBox, two differently sized outer instances, and a sibling Use after a nested branch returns. The percentage-based source is compared pixel-for-pixel with an equivalent fixture using explicit dimensions.

Status: regression authored / unverified. Production behavior has not been changed in this slice. Focused/full Go tests, vet, and independent renderer comparison remain outstanding. No global SVG coverage percentage is claimed. Next L784: add nested SVG viewport transitions inside a three-level Use chain, including a sibling after the nested SVG returns; keep related cases grouped in `use_test.go` and `engine_viewport_test.go`.


## SVG protocol coverage — L784 (2026-12-17)

Added `TestThreeLevelUseChainNestedSVGViewportRestoresForSibling` to the existing `use_test.go`. The regression places a nested SVG viewport inside a three-level Use chain. A percentage-sized inner Use must resolve against the nested SVG viewBox; after that nested SVG returns, a sibling Use must resolve against the middle referenced SVG's viewBox. Two differently sized outer instances are compared pixel-for-pixel with explicit-dimension equivalents.

Status: regression authored / unverified; no production code change or conformance claim. Focused/full Go tests, vet, and independent renderer comparison remain outstanding. No global SVG coverage percentage is claimed. Next L785: exercise non-zero nested viewBox origins and percentage geometry in both the nested branch and its following sibling, retaining coverage in existing `use_test.go` and `engine_viewport_test.go`.


## L785 — Nested Use viewport percentage resolution with non-zero origins (2026-12-17)

**Area:** SVG 2 `<use>` sizing and nested SVG viewport coordinate systems.

**Regression:** `use_test.go:TestThreeLevelUseChainNonZeroNestedViewBoxOriginsRestoreForSibling`.

**Covered source-level behavior:**
- Non-zero `viewBox` origins on both the middle referenced SVG and a nested SVG viewport.
- Percentage `x`/`y` and `width`/`height` on the nested SVG viewport.
- Percentage geometry on a nested Use resolved in the nested viewBox coordinate system.
- Sibling Use percentage geometry resolved after restoring the middle referenced SVG's non-zero viewBox origin.
- Two differently sized outer Use instances compared pixel-for-pixel with explicit-coordinate equivalents.

**Status:** Implemented in test source; execution and independent renderer comparison pending. This is not a claim of complete SVG 1.1/2.0 conformance or a global coverage percentage.

**Next:** transformed nested-origin composition (non-uniform scale, rotation, skew), per-viewport overflow clipping, and stylesheet-computed viewport dimensions. Keep cases grouped in the existing Use and viewport test files.


## L786 — Affine transforms over non-zero nested Use viewports (2026-12-17)

**Area:** SVG 2 `<use>` instance transforms, nested SVG viewports, and percentage geometry.

**Regression:** `use_test.go:TestThreeLevelUseChainNonZeroOriginsUnderAffineTransforms`.

**Covered source-level behavior:**
- Reuses non-zero origins on the middle and nested SVG viewBoxes.
- Composes translation, rotation, non-uniform scale, and skew around the three-level Use chain.
- Compares percentage-based nested SVG and inner/sibling Use geometry with explicit resolved coordinates.
- Checks complete raster equality across two differently sized outer instances.

**Status:** Implemented in test source; execution and independent renderer comparison pending. This is not a claim of complete SVG 1.1/2.0 conformance or a global coverage percentage.

**Next:** direct overflow clip-boundary assertions, stylesheet-computed viewport dimensions/overflow, and geometry-bounds versus raster parity under the same affine transforms.


## L787 — Stylesheet overflow clipping for nested Use viewports (2026-12-17)

**Area:** SVG viewport overflow, referenced SVG instance clipping, CSS computed presentation, and sibling scope restoration.

**Regression:** `engine_viewport_test.go:TestNestedUseViewportStylesheetOverflowClipsAndRestoresSibling`.

**Covered source-level behavior:**
- Stylesheet class rule sets `overflow:hidden` on a nested SVG viewport.
- Stylesheet ID rule sets `overflow:hidden` on a referenced SVG definition.
- Pixel samples assert painted content within the nested viewport and transparency outside its clipping boundary.
- A later sibling is asserted to remain painted in its own parent scope.

**Status:** Test authored; raster expectations and CSS behavior are unverified until the focused Go test and independent renderer comparison run. No complete-conformance or global coverage percentage is claimed.

**Next:** verify actual pixel boundaries; add custom-property viewport sizing/overflow, affine clip boundaries, and geometry-measurement/raster parity.


## L788 — CSS custom properties in nested SVG viewport geometry (2026-12-17)

**Area:** nested SVG viewport geometry attributes, CSS custom properties, computed-value invalidation, and overflow.

**Implementation:** `engine.go:nestedSVGViewportProperty` now resolves `var()` references in nested SVG `width` and `height` XML geometry attributes. Invalid or cyclic substitutions use the existing nested viewport auto/zero fallback.

**Regressions:**
- `engine_viewport_test.go:TestNestedSVGViewportCustomPropertiesResolveDimensionsAndOverflow`
- `engine_viewport_test.go:TestNestedSVGViewportInvalidCustomPropertyUsesInitialValues`

**Covered source-level behavior:**
- Inherited custom properties in nested SVG `x`, `y`, `width`, and `height` attributes.
- Stylesheet-computed `overflow:var(...)` on nested SVG viewports.
- Invalid/unresolved custom property values and their initial-value fallback.
- Pixel-for-pixel comparison with explicit-value reference SVGs.

**Status:** Implementation and regression source committed; test execution and independent renderer comparison pending. This does not establish complete SVG conformance or a global coverage percentage.

**Next:** percentage/unitless values, nested fallback and cycle cases, geometry/raster parity, and affine clip boundaries.


## L789 — Percentage custom properties and fallback chains in nested SVG viewports (2026-12-17)

**Area:** nested SVG viewport percentage geometry, custom-property inheritance and overrides, and CSS variable fallback semantics.

**Regression:** `engine_viewport_test.go:TestNestedSVGViewportCustomPropertyPercentagesOverridesAndFallbacks`.

**Covered source-level behavior:**
- Root-inherited percentage custom properties resolved against the containing viewport.
- Nested SVG local overrides of inherited width/height custom properties.
- Nested `var()` fallback expressions.
- Cyclic custom-property references recovered through a valid fallback.
- Pixel-for-pixel comparison with explicit numeric viewport geometry.

**Status:** Regression source committed; execution and independent browser comparison pending. No production code change was needed in this slice, and no global SVG conformance percentage is claimed.

**Next:** geometry-bounds/raster parity, variable-driven nested Use instances, transformed overflow clip boundaries, and property-specific invalid computed values.


## L790 — Variable-driven nested Use geometry and bounds parity (2026-12-17)

**Area:** CSS custom properties on Use instances, nested referenced SVG viewports, percentage geometry, and geometry/raster consistency.

**Regression:** `use_test.go:TestVariableDrivenNestedUseViewportMatchesGeometryBoundsAndRaster`.

**Covered source-level behavior:**
- CSS custom properties on a Use instance supply referenced viewport width/height through stylesheet declarations.
- Nested Use percentage x/y/width/height are resolved against the referenced SVG viewBox.
- The referenced inner SVG uses a non-zero viewBox origin.
- Outer Use geometry bounds are asserted directly.
- Variable-driven rendering is compared pixel-for-pixel with explicit viewport dimensions, with additional interior/exterior pixel checks.

**Status:** Regression source committed; Go execution and independent renderer comparison pending. No production code change or global conformance percentage is claimed.

**Next:** affine custom-property overflow clipping, property-specific invalid substituted dimensions, combined non-zero-origin nested Use cases, and fractional geometry/raster boundaries.


## L791 — Property-invalid substituted dimensions and affine overflow (2026-12-17)

**Area:** computed-value substitution for nested SVG dimensions, overflow custom properties, transformed viewport clipping, and sibling state restoration.

**Regressions:**
- `engine_viewport_test.go:TestNestedSVGViewportPropertyInvalidCustomPropertyTokensUseAuto`
- `engine_viewport_test.go:TestNestedSVGCustomPropertyOverflowClipsUnderAffineTransformAndRestoresSibling`

**Covered source-level behavior:**
- Successful `var()` substitution whose result is not accepted by the current nested SVG length parser, compared with explicit auto/100% sizing.
- Inherited custom-property overflow resolving to hidden.
- Local custom-property override resolving overflow to visible.
- Clip behavior under translation, rotation, and non-uniform scaling.
- Pixel-for-pixel comparison against explicit overflow declarations, including a following sibling.

**Status:** Regression source committed; Go execution and independent browser comparison pending. No production change or global conformance percentage is claimed.

**Next:** verify normative length-token semantics, combine variable-driven nested Use with non-zero origins and transforms, assert exact clip edges, and cover fractional geometry/raster boundaries.


## L792 — Fractional variable-driven nested Use with non-zero origin (2026-12-17)

**Regression:** `use_test.go:TestVariableDrivenNestedUseNonZeroOriginFractionalViewportUnderTransform`.

**Coverage:**
- Custom-property-driven fractional Use viewport dimensions.
- Nested referenced SVG with non-zero viewBox origin.
- Percentage position and dimensions on nested Use.
- Ancestor translation, rotation, and non-uniform scale.
- Direct Use geometry-bounds assertion.
- Pixel-for-pixel comparison against an explicit-dimension reference.

**Status:** Regression source committed; Go execution and independent browser comparison pending. No production code change or global SVG conformance percentage is claimed.

**Next:** verify normative length grammar and browser behavior, test invalid overflow values/CSS-wide keywords, fractional viewport origins, and transforms directly on variable-driven Use instances.


## L793 — Invalid overflow and transformed fractional Use instance (2026-12-17)

**Regressions:**
- `engine_viewport_test.go:TestNestedSVGCustomPropertyOverflowInvalidAndCSSWideKeywords`
- `use_test.go:TestVariableDrivenNestedUseInstanceTransformWithFractionalViewportOrigin`

**Coverage:**
- Invalid custom-property overflow computes to the initial visible behavior.
- CSS-wide `initial` and explicit `inherit` behavior, including inherited hidden clipping.
- Pixel samples beyond nested viewport boundaries.
- Transform directly on a variable-driven Use instance.
- Use XML width/height attributes resolved from custom properties.
- Fractional nested SVG x/y origins, non-zero viewBox origin, and percentage nested Use geometry.
- Raster parity against explicit computed geometry.

**Normative note:** SVG 2 distinguishes nested SVG/Use width and height XML attributes from CSS sizing properties, and defines x/y as length-percentage geometry properties. No production change or conformance percentage is claimed from this review.

**Status:** Regression source committed; Go execution and independent browser comparison pending.

**Next:** verify var() in XML geometry attributes, unitless and absolute dimensions, transformed Use bounds, and exact fractional overflow edges.


## L794 — XML geometry custom properties, absolute lengths, and fractional clipping (2026-12-17)

**Regressions:**
- `engine_viewport_test.go:TestNestedSVGViewportXMLGeometryCustomPropertiesAbsoluteAndUnitlessLengths`
- `engine_viewport_test.go:TestNestedSVGViewportCustomPropertyFractionalOverflowEdges`
- `use_test.go:TestUseXMLGeometryCustomPropertiesAbsoluteLengthsAndTransformedBounds`

**Coverage:**
- `var()` substitution in nested SVG XML x/y/width/height attributes.
- CSS absolute length conversion (in, pt, cm) and unitless user-unit dimensions.
- Exact fractional nested viewport clip edges, checked at interior and exterior pixel centers.
- `var()` substitution in Use XML x/y/width/height attributes using absolute lengths.
- Direct Use-instance geometry-bounds assertions and pixel parity under a transform on the Use element.

**Status:** Regression source committed; local Go execution and independent browser/reference comparison remain pending. These cases add no production change and do not increase a global conformance percentage.

**Next:** audit XML geometry attributes on image/foreignObject and referenced SVG/symbol instances for the same length grammar; test negative/zero/overflowing substituted lengths and invalid-at-computed-value behavior, then compare the exact fractional boundary behavior with an independent renderer.


## L795 — Image and foreignObject geometry custom-property lengths (2026-12-17)

**Regressions:**
- `image_element_test.go:TestImageGeometryCustomPropertiesAbsoluteLengthsMatchExplicitGeometry`
- `image_element_test.go:TestImageInvalidCustomPropertyDimensionUsesAutoIntrinsicSizing`
- `image_element_test.go:TestForeignObjectGeometryCustomPropertiesAbsoluteLengthsMatchExplicitBounds`

**Coverage:**
- Image x/y/width/height XML geometry attributes resolve CSS custom properties containing absolute CSS lengths (`in`, `pt`, `cm`).
- Image geometry bounds and raster output match explicit numeric user-unit geometry.
- Cyclic custom-property substitution invalidates the winning image width at computed-value time; the width follows image auto/intrinsic sizing and matches an explicit `width="auto"` reference.
- foreignObject x/y/width/height custom-property geometry resolves to the same absolute-length bounds as explicit numeric values.
- Related tests remain grouped in the existing `image_element_test.go`; no new test files or production changes were added.

**Status:** Regression source committed; Go execution and independent browser comparison remain pending. This increment confirms source-level geometry plumbing, not runtime conformance or a global coverage percentage.

**Next L796:** audit SVG2 geometry host/property applicability and computed-value behavior across `rect`, `circle`, `ellipse`, `line`, `image`, `foreignObject`, nested `svg`, and `use`. Add grouped tests for custom-property lengths, CSS-wide keywords, cyclic/invalid substitutions, negative and zero dimensions, and percentage axis/normalized-diagonal bases. Keep tests in existing geometry/image/use test files; do not create one-off files.


## L796 — Complete geometry host matrix and replaced-element percentage bases (2026-12-17)

**Regressions:**
- `engine_viewport_test.go:TestSVGGeometryCSSPropertyCompleteHostMatrix`
- `image_element_test.go:TestImageCSSGeometryPercentagesUseViewportAxisBases`
- `image_element_test.go:TestForeignObjectCSSGeometryPercentagesUseViewportAxisBases`

**Coverage:**
- Complete CSS geometry-property applicability table for cx/cy/r/rx/ry/x/y/width/height across their SVG 2 host elements, including root versus nested SVG sizing.
- Explicit rejection of geometry CSS properties on non-SVG namespace elements and unsupported SVG hosts.
- Image CSS x/width percentages resolve against viewport width; y/height percentages resolve against viewport height.
- Image computed percentage geometry is checked against both analytical bounds and pixel-for-pixel explicit-length rendering.
- foreignObject CSS percentage geometry is checked against expected axis-based bounds.
- Tests remain grouped in existing `engine_viewport_test.go` and `image_element_test.go`; no new test files or production changes.

**Specification audit:** the host matrix follows SVG 2 Geometry Properties §7.1–§7.8. In particular, CSS width/height apply to rect, image, foreignObject and the outermost svg, but not nested svg, use, or symbol. x/y apply to svg, rect, image, and foreignObject. See https://www.w3.org/TR/SVG2/geometry.html.

**Status:** regression source committed; local Go execution and independent browser pixel comparison remain pending. No global conformance percentage is claimed.

**Next L797:** audit percentage and min/max sizing interactions for image/foreignObject, including CSS custom-property percentages, min/max constraints, zero dimensions, and negative values that compute to auto. Then compare the same fixtures with a browser SVG renderer. Keep tests in the existing image and viewport test files.


## L797 — Image and foreignObject percentage sizing constraints (2026-12-17)

**Regressions:**
- `engine_viewport_test.go:TestImageCustomPropertyPercentagesApplyAxisSpecificMinMax`
- `engine_viewport_test.go:TestForeignObjectCustomPropertyPercentagesApplyAxisSpecificMinMax`
- `engine_viewport_test.go:TestForeignObjectZeroDimensionsRemainEmptyWithZeroMinimums`

**Coverage:**
- CSS custom-property substitution for image x/y/width/height percentage geometry.
- `min-width` and `max-height` percentage constraints resolve on their respective horizontal and vertical viewport axes.
- Image and foreignObject used bounds reflect min/max constraints after percentage substitution.
- A zero-by-zero foreignObject with zero minimum constraints remains empty; child HTML content is not used for shrink-to-fit sizing.
- Tests are grouped in the existing `engine_viewport_test.go`; no new test file or production change.

**Specification audit:** SVG 2 Geometry Properties §7.8 states that image auto sizing uses intrinsic dimensions/aspect ratio, foreignObject auto dimensions are zero, and used width/height may be constrained by min/max properties. Percentage x/y and sizing references follow the current SVG viewport axes. See https://www.w3.org/TR/SVG2/geometry.html.

**Status:** regression source committed; Go execution and independent browser comparison pending. No global conformance percentage is claimed.

**Next L798:** inspect image sizing when one/both dimensions are auto and min/max constraints transfer through intrinsic aspect ratio; cover percentage constraints, custom properties, contradictory min/max, and intrinsic dimensions. Compare against a browser implementation. Keep tests in existing image/viewport test files.


## L798 — Intrinsic image sizing and min/max ratio transfer (2026-12-17)

**Regressions:**
- `image_element_test.go:TestImageBothAutoDimensionsResolveCustomPropertyMinMaxConflicts`
- `image_element_test.go:TestImageAutoWidthTransfersCustomPropertyPercentageMinHeight`

**Coverage:**
- Both image width and height set to auto with intrinsic 2:1 aspect ratio.
- Custom-property min-width/max-width conflict where minimum exceeds maximum.
- Minimum and maximum height constraints transferred to the auto width through intrinsic aspect ratio.
- Percentage min-height resolved against the active viewport height before ratio transfer.
- Bounds and rendered image pixels checked for the constrained intrinsic image.
- Tests grouped in existing `image_element_test.go`; no new test file or production code change.

**Status:** regression source committed; Go execution and independent browser comparison pending. No global SVG coverage percentage is claimed.

**Next L799:** audit image sizing with one explicit dimension and one auto dimension under simultaneous min/max constraints on both axes, including aspect-ratio transfer and constraint conflict ordering. Add nested viewport and CSS-wide keyword/custom-property cases where supported; compare computed used bounds and raster pixels with a browser SVG renderer.


## L799 — One-auto-dimension image constraints (2026-12-17)

**Regressions:**
- `image_element_test.go:TestImageOneAutoDimensionAppliesBothAxisMinMaxConstraints`
- `image_element_test.go:TestImageOneExplicitDimensionResolvesCSSWideAndCustomMinMax`

**Coverage:**
- Explicit width with auto height, intrinsic aspect-ratio calculation, and independent min/max constraints on both axes.
- Conflicting min/max values on each axis; verifies the minimum constraint takes precedence in the current used-size resolution.
- CSS-wide `initial` reset and custom-property max-height.
- Geometry bounds and rendered image pixels checked.
- Tests grouped in existing `image_element_test.go`; no new test file or production code change.

**Status:** regression source committed; Go execution and independent browser comparison pending. No global SVG coverage percentage is claimed.

**Next L800:** extend image geometry sizing coverage to nested SVG viewports and percentage min/max constraints with one explicit dimension; audit both width-explicit and height-explicit permutations, invalid-at-computed-value custom properties, and intrinsic SVG versus raster image dimensions.


## L800 — Nested viewport image constraints and embedded SVG intrinsic ratio (2026-12-17)

**Regressions:**
- `image_element_test.go:TestImageExplicitWidthAutoHeightPercentageMinHeightUsesNestedViewport`
- `image_element_test.go:TestImageExplicitHeightAutoWidthPercentageMinWidthUsesNestedViewport`
- `image_element_test.go:TestEmbeddedSVGImageAutoDimensionsUseIntrinsicViewBoxRatio`

**Coverage:**
- Explicit-width/auto-height and explicit-height/auto-width permutations.
- CSS custom-property percentage min constraints resolve against the nested SVG viewport's corresponding axis.
- Embedded SVG with viewBox-only intrinsic aspect ratio sizes an image with both dimensions auto.
- Geometry bounds and embedded SVG raster output are checked.
- Tests grouped in existing `image_element_test.go`; no new test file or production change.

**Status:** regression source committed; Go execution and independent browser comparison pending. No global SVG coverage percentage is claimed.

**Next L801:** audit embedded SVG intrinsic sizing when width/height attributes are independently present, absent, percentage, or auto; cover viewBox-only, width/height-only, and viewBox plus explicit dimensions. Verify missing intrinsic ratio fallback and min/max constraints against SVG 2/CSS replaced-element sizing rules.


## L801 — Embedded SVG intrinsic aspect-ratio precedence (2026-12-17)

**Regressions:**
- `image_element_test.go:TestEmbeddedSVGIntrinsicAspectRatioDimensionPrecedence`
- `image_element_test.go:TestEmbeddedSVGIntrinsicAspectRatioConvertsAbsoluteUnits`

**Coverage:**
- Both absolute root dimensions take precedence over a conflicting viewBox ratio.
- A valid viewBox supplies intrinsic ratio when only one absolute dimension exists.
- Percentage and auto root dimensions are not treated as absolute intrinsic dimensions.
- Missing or invalid viewBox leaves the resource without an intrinsic ratio.
- Absolute physical units (cm/pt) are normalized to CSS pixels before ratio calculation.
- Tests grouped in existing `image_element_test.go`; no production change.

**Status:** regression source committed; Go execution and independent browser comparison pending. No global SVG coverage percentage is claimed.

**Next L802:** exercise the complete decode-and-layout path for embedded SVGs across absolute dimensions, viewBox-only, percentage/auto root dimensions, and no intrinsic ratio. Verify fallback to the referencing image's target rectangle and min/max constraints; add rendering comparisons where deterministic.


## L802 — Embedded SVG CSS intrinsic dimensions vs raster resolution (2026-12-17)

The L800 viewBox-only regression exposed a sizing-model defect: the embedded SVG's bounded working raster dimensions (for example, 1024×512) were being mistaken for CSS intrinsic dimensions. A viewBox contributes an intrinsic aspect ratio, not its user-unit width and height and not the renderer's raster allocation size.

**Implementation:**
- `embeddedSVGRaster` now carries CSS intrinsic width/height independently from its backing raster and viewport pixel bounds.
- Absolute root width/height dimensions are retained; a single absolute dimension is combined with a valid intrinsic ratio.
- When only an intrinsic ratio exists, natural dimensions are absent and auto/auto sizing uses the default 300×150 object-size rectangle with a contain fit.
- With no intrinsic dimensions or ratio, the default 300×150 object size is used.
- Image geometry sizing now reads CSS intrinsic dimensions rather than the internal raster resolution.

**Regressions:**
- `TestEmbeddedSVGIntrinsicDimensionsUseDefaultObjectSize`
- `TestEmbeddedSVGImageAutoDimensionsUseCSSIntrinsicDefaultObjectSize`
- Updated L800 `TestEmbeddedSVGImageAutoDimensionsUseIntrinsicViewBoxRatio` to expect the CSS default object size, not viewBox user units.

**Status:** implementation and source tests committed; Go execution and independent browser comparison pending. No global SVG coverage percentage is claimed.

**Next L803:** audit root SVG intrinsic single-dimension behavior, CSS absolute units and root CSS sizing interactions; validate the default object-size and min/max constraint matrix end-to-end, including one specified image dimension and both-auto cases.

## L803 — Root SVG single-dimension intrinsic sizing (2026-12-17)

Updated root SVG intrinsic-size resolution so one absolute width or height combines with a valid viewBox ratio to derive the missing intrinsic dimension. The path retains 96-dpi absolute-unit conversion and uses the computed root CSS value, including stylesheet and custom-property declarations.

Grouped regressions were added to the existing svg2image_test.go:
- width-only in inches and height-only in points;
- stylesheet width in centimeters and custom-property width in inches;
- percentage width/height remaining non-intrinsic while the viewBox supplies the ratio.

Status: implementation and regression source committed on main; Go tests, gofmt, vet, and independent browser comparison have not been run. This is targeted sizing coverage, not a global SVG conformance claim.

### Next implementation plan — L804

1. Audit root SVG min/max constraints against the CSS default sizing algorithm when the intrinsic ratio transfers constraints between width and height.
2. Cover min-width/max-width and min-height/max-height independently and in conflicting cross-axis combinations, including percentage constraints resolved from the supplied fallback viewport.
3. Exercise one absolute dimension plus viewBox ratio under min/max constraints, and both-auto/viewBox-only cases with the 300×150 default object size where applicable.
4. Verify CSS-wide keywords and invalid custom-property substitutions for root width/height and min/max properties; ensure invalid declarations do not revive lower-priority presentation attributes.
5. Keep regressions in svg2image_test.go and image_element_test.go; do not create per-case files.
6. Run focused tests, go test ./..., go vet ./..., and deterministic browser comparisons when a Go/browser environment is available; label unexecuted checks as unverified.

No global SVG conformance percentage is assigned.
## L804 — Root SVG min/max sizing constraints (2026-12-17)

Audited the existing root SVG constraint path against SVG 2 geometry sizing rules. The implementation already applies max constraints before min constraints (so min wins when the pair conflicts), resolves percentage constraints against the corresponding fallback viewport axis, and resolves CSS custom properties. This iteration strengthens regression coverage rather than duplicating that implementation.

Added grouped cases to the existing svg2image_test.go:
- max-width clamping and min-height expansion;
- conflicting min-width/max-width, verifying minimum wins;
- percentage min-width/max-height using separate width/height references;
- custom-property min/max constraints and unresolved var() values;
- end-to-end Render output dimension inference from the constrained viewport ratio.

Status: tests committed on main; test execution, gofmt, go vet, and browser comparison remain unverified.

### Next implementation plan — L805

1. Compare root SVG intrinsic sizing and used sizing against the SVG 2 Default Sizing Algorithm, especially percentage/auto dimensions and the distinction between intrinsic dimensions and the intrinsic aspect ratio.
2. Verify one absolute dimension plus viewBox ratio when the other dimension is percentage or auto, including CSS cascade overrides.
3. Test root SVG with absent, malformed, zero-sized, and negative-sized viewBox values, confirming parser error policy and fallback behavior.
4. Check whether root SVG sizing constraints should affect intrinsic aspect ratio or only the concrete used viewport; add specification-backed tests before changing behavior.
5. Keep tests grouped in svg2image_test.go and image_element_test.go.
6. Run focused tests, go test ./..., go vet ./..., and compare with a browser/WPT fixtures when execution infrastructure is available.

No global SVG conformance percentage is assigned.
## L805 — Root SVG viewBox validity and intrinsic-ratio boundaries (2026-12-17)

Cross-checked root SVG intrinsic sizing against SVG 2 §8.12 and viewBox parsing against SVG 2 §8.6. Intrinsic width/height must not be taken from auto or percentage values; intrinsic aspect ratio comes from two absolute sizing dimensions first, otherwise from a correctly specified viewBox. A negative viewBox width or height invalidates the attribute (treated as absent), while a zero extent remains present and disables rendering of that SVG element.

Added grouped regression coverage in the existing svg2image_test.go:
- negative viewBox width and height are treated as absent;
- zero viewBox width and height remain present;
- malformed viewBox syntax is rejected;
- an invalid negative viewBox does not supply an intrinsic aspect ratio when only one root dimension is absolute.

Implementation was not changed in this pass: the existing parseViewBox behavior already matches the negative-versus-zero distinction. The test suite, formatting, and browser/WPT comparisons remain unverified in this environment.

### Next implementation plan — L806

1. Audit the root SVG's CSS width/height cascade against SVG 2 and CSS Images 3: presentation attributes, stylesheet declarations, inline declarations, and custom-property substitution.
2. Add cases for width:auto/height:absolute, width:percentage/height:absolute, and the inverse combinations; distinguish intrinsic dimensions from the intrinsic aspect ratio.
3. Verify CSS-wide keywords and invalid-at-computed-value declarations do not incorrectly revive lower-priority presentation attributes.
4. Verify the CSS Images default object size (300×150) is applied per missing intrinsic dimension when a viewBox supplies only an aspect ratio.
5. Keep all cases in svg2image_test.go and image_element_test.go; avoid per-case test files.
6. Run focused tests, go test ./..., go vet ./..., and compare output against browser/WPT references when execution infrastructure is available.

No global SVG conformance percentage is assigned.
## L806 — Root SVG sizing cascade and CSS-wide rollback (2026-12-17)

Audited the root width/height path through SVG presentation attributes, stylesheet declarations, inline declarations, and CSS-wide keywords. SVG presentation attributes are author-origin presentation hints; CSS `revert` therefore rolls back that origin and must not fall through to the XML width/height attribute.

Found and fixed a root-sizing fallback bug: `styleProperty` correctly reported a winning `revert` as no author-origin value, but `rootSVGDimensionValue` then directly read the XML attribute and resurrected the presentation hint. It now recognizes a winning inline or stylesheet `revert` and resolves the root dimension as `auto` rather than reviving the attribute.

Added grouped regressions in `svg2image_test.go` for stylesheet-over-attribute precedence, inline-over-stylesheet precedence, `!important`, inline and stylesheet `revert`, and root `initial`/`unset`/`inherit` behavior with a viewBox.

Normative references: SVG 2 Geometry Properties §7.8 (outermost `svg` treats used `auto` width/height as 100%); SVG 2 Coordinate Systems §8.12 (auto and percentage values do not provide intrinsic dimensions); CSS Cascading and Inheritance §6.4 (SVG presentation attributes enter the author origin and are included in `revert`).

Execution note: tests, gofmt, go vet, and independent browser/WPT comparisons were not run in this environment.
## L807 — Embedded SVG computed intrinsic sizing (2026-12-17)

Found a sizing coverage gap: `svgIntrinsicAspectRatio` and `svgEmbeddedIntrinsicDimensions` read only the embedded root's XML `width`/`height` attributes. SVG 2 §8.12 defines intrinsic dimensions and intrinsic aspect ratio from the root SVG sizing properties, so stylesheet, inline, and custom-property declarations must participate in the cascade.

Updated both helpers to use the shared root sizing-property resolver. Added grouped tests in the existing `image_element_test.go` for stylesheet overrides, inline overrides, custom-property dimensions, one absolute CSS dimension plus viewBox ratio, and percentage dimensions remaining non-intrinsic.

References: SVG 2 §8.12 intrinsic sizing (computed sizing properties; auto and percentages excluded from intrinsic dimensions); CSS Images 3 §4.3.1 default sizing algorithm (single specified dimension combines with natural aspect ratio; otherwise default object sizing applies).

Validation status: GitHub source commits are confirmed; Go tests, gofmt, go vet, and browser/WPT comparison have not been run in this environment.
## L808 — Embedded SVG CSS cascade edge cases (2026-12-17)

Extended the embedded intrinsic-sizing audit beyond ordinary stylesheet/inline declarations. Added grouped regressions for `initial` and `unset`, inline and stylesheet `revert`, stylesheet `revert-layer`, specificity plus `!important`, important named-layer precedence over inline important declarations, and cyclic custom properties with a `var()` fallback.

Added an end-to-end `<image>` regression proving that stylesheet-computed embedded root dimensions determine the image's auto-sized geometry and rendered pixels. All cases remain in the existing `image_element_test.go`; no new test file was added.

Implementation audit outcome: the shared cascade and CSS-variable resolver already provide the expected values for these cases, so this pass adds regression coverage without changing production code. The Go test suite, gofmt, go vet, and browser/WPT comparisons have not been executed in this environment.
## L809 — Separate SVG intrinsic sizing from the default object size (2026-12-17)

Found and fixed a default-sizing error in embedded SVG images. Previously, when an SVG had no intrinsic aspect ratio, the implementation substituted the 300×150 default object size and then derived a synthetic 2:1 ratio from it. That incorrectly changed the missing axis when only one `<image>` dimension was specified.

Embedded SVG raster metadata now keeps natural width, natural height, and natural aspect ratio as separate facts. The concrete-size resolver follows the CSS Images default sizing algorithm: a missing axis uses the intrinsic ratio when present, otherwise its natural dimension when present, otherwise the corresponding default-object dimension (300 width / 150 height). `preserveAspectRatio` fitting is skipped when the resource has no intrinsic ratio, so the image fills its positioning rectangle as required.

Added grouped end-to-end cases in `image_element_test.go` for no intrinsic dimensions with width-only/height-only/both-auto sizing, a natural width without a ratio, and one explicit image dimension using the remaining natural dimension. Each case checks geometry bounds and a rendered pixel.

Normative references: SVG 2 Geometry Properties §7.8 (image auto sizing); SVG 2 Embedded Content (no intrinsic ratio means fill positioning rectangle); CSS Images 3 §4.3.1 (default sizing algorithm distinguishes natural dimensions, natural ratio, and default object size).

Validation: source and test changes are committed on main. Go tests, gofmt, go vet, and browser/WPT comparison have not been run in this environment.
## L810 — ViewBox-only intrinsic ratio and absolute-dimension precedence (2026-12-17)

Added a grouped end-to-end matrix in `image_element_test.go` for embedded SVGs whose only intrinsic sizing signal is `viewBox`. The default 300×150 object size is contain-fitted to wide (4:1), square (1:1), and tall (1:4) ratios, producing 300×75, 150×150, and 37.5×150 respectively. Each case checks `<image>` geometry bounds and an interior rendered pixel.

Added a precedence regression where the embedded root has absolute width=40 and height=20 but a square viewBox. SVG 2 intrinsic ratio precedence uses the absolute root dimensions (2:1), while the viewBox continues to define child-coordinate mapping. The referencing `<image>` therefore has 40×20 intrinsic dimensions.

Specification basis: SVG 2 §8.12 computes the intrinsic ratio from two absolute root dimensions first, and otherwise from a valid viewBox. SVG 2 Embedded Content states that an image without intrinsic ratio ignores the referencing preserveAspectRatio and fills its positioning rectangle.

Validation: test additions are committed on main; no Go test, gofmt, go vet, or browser/WPT execution was available in this pass.

### L811 — embedded SVG root constraints and image fitting (2026-12-17)

Added grouped cases to the existing `image_element_test.go`:
- root min/max constraints are kept distinct from embedded SVG natural width/height and intrinsic ratio metadata; used root dimensions are checked independently;
- min/max constraints on the referencing `<image>` constrain the concrete object dimensions independently, with geometry-bound and rendered-pixel assertions;
- non-square embedded SVG content is checked under `meet`, `slice`, and `none`, including top/middle/bottom alignment and a deliberately conflicting embedded-root `preserveAspectRatio`.

The matrix verifies the referencing `<image>` controls fitting. Existing L799/L800 coverage remains responsible for CSS `auto`, percentages, zero/negative values, CSS-wide values, custom properties, and nearest nested viewport percentage bases.

Status: source-authored and committed on `main`; no Go test, gofmt, go vet, or browser/WPT execution is claimed. Normative references: SVG 2 Geometry Properties §7.8, Coordinate Systems §8.12, Embedded Content, and CSS Images 3 §4.3.1.


### L812 — embedded SVG overflow clipping and root min/max cascade (2026-12-17)

Added grouped regressions to `image_element_test.go`:
- `TestEmbeddedSVGRootOverflowAndReferencingImageClipMatrix` separates root SVG overflow expansion from the referencing image's clipping boundary. It covers default/hidden/visible root overflow, inline CSS overflow, and default/hidden/visible image overflow with distinct root viewport and image positioning dimensions.
- `TestEmbeddedSVGRootMinMaxConstraintCascadeMatrix` covers stylesheet and inline cascade, custom-property substitution, percentage minimum/maximum constraints with explicit reference sizes, width/height axes, and minimum-over-maximum conflict resolution.

No production-code change was made in this pass; the inspected implementation already separates embedded root raster expansion from the outer image clipping rectangle. Tests remain grouped in the existing image-element test file.

Status: committed source regressions only. Go execution, gofmt, go vet, and browser/WPT validation were not run and are not claimed. Normative focus: SVG 2 Embedded Content and Geometry Properties §7.8; CSS Overflow; CSS Cascading and Inheritance; CSS Values and Units.


### L813 — preserveAspectRatio alignment and fractional geometry (2026-12-17)

Added grouped tests to `image_element_test.go`:
- `TestEmbeddedSVGImagePreserveAspectRatioNineWayAlignment` covers xMin/xMid/xMax and yMin/yMid/yMax using paired wide and tall intrinsic viewBox ratios. It tests `meet` and `slice` with localized painted markers so alignment changes are visible in raster assertions, and includes `defer` syntax.
- `TestEmbeddedSVGImageFractionalPositioningBounds` checks fractional x/y/width/height geometry bounds and confirms interior/exterior raster behavior.

These cases extend the earlier non-square meet/slice/none matrix. No production implementation change was justified in this test-focused pass.

Validation: source authored and committed only; tests, gofmt, go vet, and browser/WPT were not executed. No pass claim is made.


### L814 — CSS geometry cascade against SVG presentation attributes (2026-12-17)

Added `TestImageCSSGeometryCascadeAgainstPresentationAttributes` to the existing `image_element_test.go`. It covers stylesheet-over-presentation-hint behavior, selector specificity, equal-specificity source order, inline normal style, stylesheet `!important` against normal inline style, and inline `!important` against stylesheet `!important`. Assertions compare geometry bounds with actual rendered pixels.

No production-code change was made. Source regressions are committed but have not been executed; gofmt, Go tests, vet, and browser/WPT remain unverified.


### L815 — image geometry CSS-wide keywords and stylesheet placement (2026-12-17)

Added grouped regressions to `image_element_test.go`:
- `TestImageGeometryCSSWideAndInvalidComputedValues` covers `initial`, `unset`, `revert`, `revert-layer`, named author layers, `var()` fallbacks, cyclic variables, and invalid-at-computed-value substitutions for `x`, `y`, `width`, and `height`. It checks computed geometry strings and concrete bounds for the resolved cases.
- `TestImageCSSGeometryStylesheetAfterTargetElement` verifies a style element appearing after its target image still participates in the cascade and that later equal-specificity stylesheet declarations win.

Source review found the existing cascade and geometry-property helpers already model these paths, so no production change was made. Tests have been authored but not executed; gofmt, Go tests, vet, and browser/WPT remain unverified.


L815 follow-up: aligned 31 existing `nodeGeometryBoundsWithViewport` calls in `image_element_test.go` with the current function signature by supplying a nil temporary-surface budget. This prevents the expanded test suite from retaining stale call arity. Go compilation and test execution remain unverified.


### L816 — SVG geometry CSS property applicability matrix (2026-12-17)

Added `TestSVGGeometryCSSPropertyApplicabilityMatrix` in the existing `image_element_test.go`. It checks the CSS applicability matrix for `cx`, `cy`, `r`, `rx`, `ry`, `x`, `y`, `width`, and `height`, including unsupported `use`, `symbol`, and generic `g` hosts, a non-SVG namespace element, and the outermost-vs-nested `svg` distinction for CSS sizing properties. Same-named XML attributes are present in the fixture to ensure they do not masquerade as CSS declarations on unsupported hosts.

Specification cross-check: SVG 2 Geometry Properties §§7.1–7.8: https://www.w3.org/TR/SVG/geometry.html . The inspected host matrix already matches the applicability rules, so no production-code change was needed. The new Go test has not been executed; formatting, compilation, package tests, vet, and WPT remain unverified.


### L817 — negative SVG geometry values (2026-12-17)

Added `TestSVGGeometryNegativeValueSemantics` in the existing `image_element_test.go`. Coverage distinguishes signed coordinate properties from non-negative radii/sizes, checks negative CSS values and negative XML presentation attributes separately, exercises `var()` substitution to a negative value, and verifies a negative CSS size overrides a positive presentation hint. Used-value checks cover negative circle radius and negative rectangle/ellipse corner radii with the opposite radius specified.

Source inspection found existing geometry consumers already convert negative sizes to auto/zero and disable negative circle radii; this pass adds regression coverage without a production code change. Tests are not executed; formatting, compile, full Go tests, vet, and WPT remain unverified.

L817 fixture maintenance: corrected CSS test fixtures to pass complete declaration lists into the inline `style` attribute, including the custom-property substitution case. No Go test execution has been performed.


### L818 — negative geometry rasterization and shape min/max constraints (2026-12-17)

Added two grouped regression tests to `image_element_test.go`:

- `TestSVGNegativeGeometryValuesRenderWithPropertySpecificUsedValues`: parsed-SVG rendering verifies signed coordinates, disabled negative-radius circles, zero-used-size negative-width rectangles, and negative ellipse `rx` fallback to the other radius.
- `TestSVGGeometryMinMaxConstraintsOnRectAndForeignObject`: verifies independent axis constraints, min-over-max normalization, percentage viewport bases, `foreignObject` support, CSS-wide initial/unset, and unresolved custom-property behavior.

Existing image-specific tests already cover intrinsic-ratio transfer, nested viewport percentages, and independent explicit-dimension constraints; no duplicate image cases were added. No production change was needed after source inspection. Tests and formatting have not been executed.


### L819 — SVG geometry min/max constraint value resolution (2026-12-17)

Added `TestSVGGeometryMinMaxConstraintValueResolutionMatrix` to the existing `image_element_test.go`. It groups negative min/max lengths, negative and positive custom-property substitutions, `var()` fallback, percentage viewport-axis resolution, min-over-max normalization, CSS-wide reset values, `auto`/`none`, and unresolved variables.

The current source resolver supports numeric, absolute-length, percentage, and custom-property-resolved values, while CSS math functions (`calc()`, `min()`, `max()`, `clamp()`) are not evaluated by this path. They remain an explicit conformance gap for the next phase. No production code change was made.

Validation: test source committed on `main`; Go tests, gofmt, compilation, vet, and browser/WPT have not been executed.


### L820 — CSS math in SVG geometry min/max constraints (2026-12-17)

Implemented a targeted CSS math evaluator in `engine.go` and wired it into the existing min/max geometry constraint resolver. Supports `calc()`, `min()`, `max()`, `clamp()`, nested functions, arithmetic, absolute and font-relative lengths, percentages, and custom-property substitution/fallback. The evaluator rejects incompatible dimensions, length multiplication, division by zero, unknown units/functions, negative final constraint values, and non-finite results. The clamp implementation follows max(MIN, min(VAL, MAX)).

Added `TestSVGGeometryMinMaxCSSMathFunctionMatrix` in the existing `image_element_test.go` with grouped cases for valid arithmetic, mixed units, nesting, min/max/clamp, variables, invalid arithmetic, overflow, and inverted clamp bounds.

This is a targeted length-constraint subset, not full CSS Values conformance. Binary operator whitespace/tokenization, comments/escapes, full typed dimensions, and additional math functions remain open. Tests, formatting, compilation, vet, and WPT have not been executed in this session.


### L821 — CSS math tokenization and dimensional correctness (2026-12-17)

Hardened the L820 evaluator with CSS tokenization-oriented checks: whitespace is mandatory on both sides of binary plus/minus; comments are removed without inserting whitespace; a function name must be adjacent to its opening parenthesis; and unary signs must be adjacent to their numeric token. Scientific notation remains supported.

Removed the incorrect promotion of unitless zero to a length inside `calc()`. The CSS Values and Units type-checking rules keep unitless zero as a number in math expressions. Added grouped regressions to the existing `image_element_test.go` for comment boundaries, missing operator whitespace, function token adjacency, unary signs, and `calc(0 + 10px)` / `calc(10px + 0)` invalidity.

References: https://www.w3.org/TR/2024/CRD-css-values-3-20240322/#calc-syntax and https://www.w3.org/TR/css-syntax-3/#tokenization. These changes improve conformance but do not complete CSS tokenization or the full typed-math grammar. Tests and toolchain validation have not been executed.


### L822 — CSS math range clamping and clamp() none endpoints (2026-12-17)

Aligned non-negative geometry constraint math results with CSS Values and Units Level 4 range checking. A negative result from a top-level math expression is clamped to zero; negative literal lengths outside math functions remain invalid. Added support for `clamp(none, VAL, MAX)`, `clamp(MIN, VAL, none)`, and `clamp(none, VAL, none)`.

Grouped regression coverage in the existing `image_element_test.go` checks negative `calc()`, `min()`, `max()`, and `clamp()` results, negative literal rejection, intermediate negative comparison values, all `clamp()` none endpoint combinations, and actual geometry bounds for `rect` and `foreignObject`.

Reference: https://www.w3.org/TR/css-values-4/#range-checking . This is not full CSS Values Level 4 math conformance. Go tests, gofmt, compilation, vet, and WPT have not been executed.


### L823 — CSS math numeric tokens and custom-property edge cases (2026-12-17)

Expanded the consolidated `image_element_test.go` CSS math matrix to cover scientific notation (including uppercase and signed exponents), leading/trailing decimal points, malformed exponent forms, repeated decimal points, cyclic custom properties with and without fallback, and scientific notation inside a fallback.

The parser currently resolves percentages against the SVG viewport axis at the geometry constraint evaluation stage. It does not yet retain a deferred percentage component for computed-value contexts that lack an available basis. Full typed `<length-percentage>` preservation remains outstanding; no conformance claim is made for all CSS Values Level 4 math operations.

Specification references: CSS Values Level 4 type checking and computed values:
- https://www.w3.org/TR/css-values-4/#calc-type-checking
- https://www.w3.org/TR/css-values-4/#calc-computed-value

Go tests, gofmt, compilation, vet, and WPT have not been executed.


### L824 — Deferred length-percentage components in CSS geometry math (2026-12-17)

The CSS math value model now retains percentage and absolute-length components separately rather than resolving every percentage token immediately. Addition/subtraction combine corresponding components; multiplication/division by a unitless number scale both components; unary signs apply to both. The geometry constraint evaluation resolves the retained percentage against its axis-specific SVG viewport basis. Comparison functions use the same basis when selecting a result.

Regression cases were added to the existing consolidated `image_element_test.go` matrix for percentage-only sums, mixed length-percentage sums and differences, scalar multiplication/division, negative percentage terms, unary signs, and mixed-dimension `min()`/`max()`/`clamp()` comparisons.

This implementation covers the geometry used-value path where the percentage basis is known. It does not yet provide a general computed-value calculation tree or serialize unresolved percentages when no basis exists. Top-level vs nested range checking and more precise dimension distinctions remain planned.

Specification references:
- https://drafts.csswg.org/css-values/#mixed-percentages
- https://drafts.csswg.org/css-values/#calc-computed-value

Go tests, gofmt, compilation, vet, and WPT have not been executed.


### L825 — Explicit CSS math dimensions and nested calculation coverage (2026-12-17)

Added the explicit `svgCSSMathDimension` model with four variants: number, length, percentage, and length-percentage. Addition/subtraction now applies dimension compatibility rather than relying only on a length boolean. Pure percentage sums remain percentage; compatible length/percentage sums become length-percentage; number-plus-percentage remains invalid, including unitless zero. Length-like comparison functions retain compatibility in the SVG geometry length context.

Expanded the existing consolidated `image_element_test.go` matrix with zero-percentage plus length, incompatible number/percentage expressions, a 20-term percentage sum, and nested `min()` evaluation proving negative intermediate results are not clamped before the outer calculation finishes. Existing top-level range-clamping cases remain the regression baseline.

L825 remains partially complete: numeric-token conformance inventory, stylesheet/cascade custom-property integration, and percentage-basis audit remain outstanding. This is not full CSS Values Level 4 math conformance.

Normative reference: CSS Values Level 4 §§5.6.1, 10.9, 10.11, and 10.12: https://drafts.csswg.org/css-values/ .

Go tests, gofmt, compilation, vet, and WPT have not been executed.


### L826 — CSS math dimension source of truth and numeric token matrix (2026-12-17)

Removed the duplicate length boolean from svgCSSMathValue; the explicit number/length/percentage/length-percentage enum is now the sole dimension representation used by arithmetic and length-context validation.

Added more than 20 numeric token boundary regressions to the existing consolidated image_element_test.go matrix. The cases cover integer and signed dimensions, decimal mantissas, exponent variants, case-insensitive units, unknown/split units, whitespace-separated units, unitless values in a length context, incomplete exponents, bare decimal points, and malformed repeated decimal/exponent sequences.

This remains a targeted numeric scanner, not a complete CSS Syntax tokenizer. Escaped identifiers and all tokenizer start-state rules remain outside the current implementation. Stylesheet/cascade integration and percentage-reference audits remain outstanding.

Reference: CSS Syntax Level 3 §4.3.7: https://www.w3.org/TR/css-syntax-3/#consume-numeric-token .

Go tests, gofmt, compilation, vet, and WPT have not been executed.


### L827 — Stylesheet cascade and custom-property geometry integration (2026-12-17)

Added parsed-SVG integration cases proving that stylesheet custom properties reach SVG min-width geometry constraints. Coverage includes stylesheet declarations, ancestor inline inheritance, inline override, important stylesheet versus normal inline, important inline versus important stylesheet, nested fallback chains, and cyclic stylesheet custom properties with fallback.

Each case checks the used min-width and actual rectangle geometry bounds after SVG parsing. This exercises the stylesheet rule collector, cascade selection, inherited custom-property lookup, var() expansion, geometry constraint evaluation, and geometry bounds path together.

The integration matrix does not establish full CSS cascade conformance. Nested ancestor stylesheet inheritance, invalid-at-computed-value behavior, and per-element percentage reference selection remain open.

Reference: CSS Cascading and Inheritance Level 5 §§4, 6, and 7: https://drafts.csswg.org/css-cascade-5/ .

Go tests, gofmt, compilation, vet, and WPT have not been executed.


### L828 — Custom-property inheritance and invalid-at-computed-value integration (2026-12-17)

Added parsed-SVG geometry cases for multi-level inheritance of stylesheet custom properties, child override, explicit inherit/unset/initial, and invalid-at-computed-value behavior at the `var()` consumer. A present custom property with an invalid geometry token does not activate the outer fallback; a custom property whose nested substitution fails can use the consuming fallback.

These tests complement L827's cascade and rendered rectangle-bound matrix. The percentage reference audit across nested SVG, foreignObject, and image remains open, as do broader rendered cases for these element types and additional cascade-layer interactions.

References: CSS Cascade Level 5 §7.2 and CSS Custom Properties Level 1 §3:
- https://drafts.csswg.org/css-cascade-5/
- https://drafts.csswg.org/css-variables-1/

Go tests, gofmt, compilation, vet, and WPT have not been executed.


### L829 — Percentage geometry constraints across SVG viewport hosts (2026-12-17)

Added `TestSVGGeometryMinMaxPercentagesUseElementViewportAxis` to the existing `image_element_test.go` module suite. The grouped parsed-SVG cases cover:

- A `rect` inside a nested, non-square SVG viewport with a non-zero viewport position and explicit `viewBox`; `min-width:50%` and `min-height:25%` are measured against the nested viewport's corresponding axes.
- `foreignObject` percentage min-width/min-height against the containing viewport width and height.
- `image` percentage min-width/min-height against the containing viewport width and height.

Each case checks actual geometry bounds rather than only the parsed declaration or constraint resolver result. The tests remain grouped with the existing CSS geometry/math matrix; no new test file was created. No production change was made because this focused source audit did not establish a resolver defect.

Status: **Implemented — unverified**. Go tests, gofmt, compilation, vet, and independent browser/WPT comparisons have not been executed. This matrix does not establish every percentage reference rule for nested `svg`, `foreignObject`, and `image`; transformed nested viewports, CSS cascade-layer interactions, and image intrinsic-sizing cross-products remain open.

References:
- SVG 2 Geometry Properties: https://www.w3.org/TR/SVG2/geometry.html
- CSS Sizing Level 3: https://www.w3.org/TR/css-sizing-3/


### L829 follow-up — Exercise nested viewport traversal

Corrected the nested-viewport case to call `nodeGeometryBoundsWithViewport` on the nested `svg` element itself, with the outer viewport dimensions supplied by the caller. The geometry traversal now has to derive the nested physical viewport and the child viewBox coordinate system before evaluating the descendant rectangle's percentage min constraints. This avoids a false-positive test that previously called the descendant rectangle directly with pre-supplied inner dimensions.

### L830 — Max constraints and percentage CSS math on geometry hosts (2026-12-17)

Added `TestSVGGeometryMaxPercentagesAndCSSMathRenderedBounds` to the existing `image_element_test.go` suite. Parsed-SVG rendered-bound cases cover `max-width` and `max-height` percentages for `rect`, `image`, and `foreignObject`; mixed percentage CSS math using `calc()` and `clamp()`; and a smaller viewport basis. The assertions verify used geometry bounds rather than only constraint helper values.

Status: **Implemented — unverified**. The nested viewport traversal regression is represented by L829; L830 currently exercises compact viewport dimensions on a top-level geometry host, not a nested host. Browser/WPT comparison, gofmt, compilation, Go tests, and vet remain outstanding. Additional work is needed for nested viewport max-constraint cases, min/max interaction under intrinsic image sizing, x/y basis independence, and cascade-layer/custom-property combinations.

References:
- SVG 2 Geometry Properties: https://www.w3.org/TR/SVG2/geometry.html
- CSS Sizing Level 3: https://www.w3.org/TR/css-sizing-3/
- CSS Values and Units Level 4: https://drafts.csswg.org/css-values/


### L831 — Nested viewport max constraints and independent x/y percentage bases (2026-12-17)

Added `TestSVGNestedViewportMaxConstraintsAndXYPercentageBases` to the existing consolidated `image_element_test.go` suite.

- The nested max-constraint case enters geometry traversal at the nested `svg` node, supplies only the outer viewport, and verifies that descendant `rect` max-width/max-height percentages resolve against the derived inner viewBox axes.
- The coordinate case verifies that nested SVG `x` and `y` percentages resolve against outer viewport width and height respectively, while descendant rect `x` and `y` resolve against the inner viewBox width and height respectively. It asserts the final transformed geometry bounds.

Status: **Implemented — unverified**. These are targeted geometry-bound regressions, not a complete percentage-reference conformance matrix. Nested non-zero viewBox origins, preserveAspectRatio letterboxing, transforms, percentage-bearing custom properties/layers, and image intrinsic sizing with simultaneous min/max constraints remain open. Go tests, gofmt, compilation, vet, and browser/WPT comparisons have not been executed.

References:
- SVG 2 Coordinate Systems, Transformations and Units: https://www.w3.org/TR/SVG2/coords.html
- SVG 2 Geometry Properties: https://www.w3.org/TR/SVG2/geometry.html
- CSS Sizing Level 3: https://www.w3.org/TR/css-sizing-3/


### L832 — Non-zero nested viewBox origin with percentage coordinates (2026-12-17)

Added `TestSVGNestedViewBoxOriginWithPercentageCoordinates` to the existing geometry test module. The case uses a non-zero viewBox origin, a non-square nested viewport, `preserveAspectRatio="none"`, and percentage x/y coordinates on a descendant rectangle. It asserts final geometry bounds after nested viewport mapping, verifying that percentage values resolve against the inner viewBox axes and that the viewBox origin is applied during coordinate mapping.

Status: **Implemented — unverified**. Additional meet/slice alignment and clipping combinations, transformed nested viewports, image intrinsic sizing, and stylesheet/cascade-layer interactions remain open. Go tests, gofmt, compilation, vet, and browser/WPT comparisons have not been executed.

Reference: SVG 2 Coordinate Systems, Transformations and Units: https://www.w3.org/TR/SVG2/coords.html .


### L833 — Nested SVG preserveAspectRatio meet/slice and viewport clipping (2026-12-17)

Added `TestNestedSVGPreserveAspectRatioMeetSliceAndViewportClip` to the existing `image_element_test.go` module suite. The raster matrix uses a non-square nested viewport and a wide viewBox to distinguish:

- `xMidYMid meet`: uniform scale-to-fit with vertical letterboxing.
- `xMidYMid slice`: uniform scale-to-cover with horizontal overflow clipped at the nested SVG viewport.

Every pixel is checked for opaque red within the expected mapped viewport region and transparency outside it. This validates observable rendering and clipping, not only transform helper output.

Status: **Implemented — unverified**. Alignment extremes (xMin/xMax and yMin/yMax), transformed nested viewport clip boundaries, non-zero viewBox origin combined with meet/slice, and CSS overflow keyword interactions remain open. Go tests, gofmt, compilation, vet, and browser/WPT comparisons have not been executed.

References:
- SVG 2 Coordinate Systems, Transformations and Units: https://www.w3.org/TR/SVG2/coords.html
- SVG 2 Clipping, Masking and Compositing: https://www.w3.org/TR/SVG2/render.html


### L834 — Nested SVG alignment offsets and fit-region assertions (2026-12-17)

Corrected the L833 raster test so it no longer treats the entire nested viewport as painted content. The meet case now separately samples painted content, horizontal letterboxing, and the region outside the nested viewport. The slice case samples painted content, its vertical letterbox, and content outside the nested viewport.

Added `TestNestedSVGPreserveAspectRatioMeetAlignmentOffsets` with asymmetric descendant geometry and representative `xMinYMin`, `xMidYMid`, and `xMaxYMax` alignments. Samples are placed away from antialiased edges to make the horizontal and vertical alignment translations observable.

Status: **Implemented — unverified**. Remaining L834 work includes the other six alignment combinations, transformed nested viewport clipping (translate/scale/rotate), non-zero viewBox origin with meet/slice, and overflow CSS keyword behavior. Go tests, gofmt, compilation, vet, and browser/WPT comparisons have not been executed.

References:
- SVG 2 Coordinate Systems, Transformations and Units: https://www.w3.org/TR/SVG2/coords.html
- SVG 2 Clipping, Masking and Compositing: https://www.w3.org/TR/SVG2/render.html


### L834 — Nested SVG preserveAspectRatio alignment offsets (2026-12-17)

Added `TestNestedSVGPreserveAspectRatioAlignmentOffsets` in the existing `image_element_test.go` suite. Asymmetric descendant rectangles make alignment offsets visible rather than merely painting the entire viewBox:

- `meet`: verifies yMin, yMid, and yMax vertical alignment.
- `slice`: verifies xMin, xMid, and xMax horizontal alignment while the nested viewport clips overflow.

The test probes painted and transparent pixels at positions that distinguish the three alignments.

Status: **Implemented — unverified**. The remaining L834 scope includes transformed nested viewport clip boundaries and non-zero viewBox origins combined with meet/slice. CSS overflow keyword combinations and image intrinsic sizing remain open. Go tests, gofmt, compilation, vet, and browser/WPT comparisons have not been executed.

References:
- SVG 2 Coordinate Systems, Transformations and Units: https://www.w3.org/TR/SVG2/coords.html
- SVG 2 Clipping, Masking and Compositing: https://www.w3.org/TR/SVG2/render.html


### L835 — Transformed nested SVG viewport clipping (2026-12-17)

Added `TestNestedSVGViewportClipFollowsTranslateTransform` to `image_element_test.go`. It applies a translation to a nested SVG with a non-square viewport and `xMidYMid meet`, then checks pixels inside the translated painted region, in the meet letterbox, at the former untransformed location, and immediately outside the translated viewport edge. This targets the transform composition used by viewport clipping rather than only testing the child geometry transform.

Status: **Implemented — unverified**. Scale/rotate transform cases, all four transformed viewport edges, non-zero viewBox origin combined with alignment, and overflow visible/hidden/clip CSS behavior remain open. Go tests, gofmt, compilation, vet, and browser/WPT comparisons have not been executed.

References:
- SVG 2 Coordinate Systems, Transformations and Units: https://www.w3.org/TR/SVG2/coords.html
- SVG 2 Clipping, Masking and Compositing: https://www.w3.org/TR/SVG2/render.html


### L836 — Scale and rotate on nested SVG viewport clipping (2026-12-17)

Added `TestNestedSVGViewportClipFollowsScaleAndRotateTransforms` in `image_element_test.go`. The scale case checks painted pixels within the scaled viewport and transparent pixels outside it. The rotate case rotates the nested viewport around its center and checks pixels inside the transformed content plus points outside the rotated viewport's axis-aligned extent. Together with the L835 translate regression, these cases exercise the three basic SVG transform operations on nested viewport clipping.

Status: **Implemented — unverified**. The cases currently exercise SVG transform attributes; CSS transform-origin/transform-box composition is not yet verified for the clipping surface. More exhaustive rotated-corner clipping, non-zero viewBox origins with alignment, and overflow keyword semantics remain open. Go tests, gofmt, compilation, vet, and browser/WPT comparisons have not been executed.

References:
- SVG 2 Coordinate Systems, Transformations and Units: https://www.w3.org/TR/SVG2/coords.html
- SVG 2 Clipping, Masking and Compositing: https://www.w3.org/TR/SVG2/render.html


### L837 — Context-consistent nested SVG viewport clip transforms (2026-12-17)

Fixed the viewport compositing path in `engine.go`: it previously derived the clip transform with the context-free `nodeTransform`, while descendant rendering uses `nodeTransformWithContext`. The clip now resolves the same computed transform using the nested SVG's parent viewport, computed font context, and parsed viewBox bounds. This brings CSS `transform-origin` and `transform-box` resolution into the viewport clip path instead of silently omitting that context.

Status: **Implemented — unverified**. Existing translate/scale/rotate raster cases cover basic SVG transform attributes, but CSS transform-origin/transform-box raster parity still needs dedicated assertions and execution. Rotated quadrilateral edge coverage, non-zero viewBox origin combinations, and overflow keyword semantics remain open. Go tests, gofmt, compilation, vet, and browser/WPT comparisons have not been executed.

References:
- SVG 2 Coordinate Systems, Transformations and Units: https://www.w3.org/TR/SVG2/coords.html
- SVG 2 Clipping, Masking and Compositing: https://www.w3.org/TR/SVG2/render.html


L837 follow-up: the context-aware transform resolver is passed the same parent style context as the content traversal (including the opacity-adjusted traversal parent), while the nested SVG's computed font size remains the transform font context. This avoids accidentally using the element's own computed style as its parent when resolving inherited transform-box behavior. This correction is also **implemented — unverified**.


### L838 — CSS transform-origin and transform-box viewport clip parity (2026-12-17)

Added `TestNestedSVGViewportClipFollowsCSSTransformOriginAndViewBox` to the existing `engine_viewport_test.go` suite. The nested SVG uses an asymmetric viewport, `transform-box:view-box`, a centered CSS rotation, and overflowing child geometry. Raster probes distinguish the rotated viewport from its original axis-aligned rectangle and check both painted content and clipped exterior points.

Status: **Implemented — unverified**. The regression specifically exercises the L837 context-aware clip-transform path. Remaining work includes stylesheet cascade and transform-box reference-box variants, rotated-corner edge probes, non-zero viewBox origins with meet/slice alignment, and the complete overflow keyword matrix. Go tests, gofmt, compilation, vet, and browser/WPT comparisons have not been executed.

References:
- SVG 2 Coordinate Systems, Transformations and Units: https://www.w3.org/TR/SVG2/coords.html
- SVG 2 Clipping, Masking and Compositing: https://www.w3.org/TR/SVG2/render.html


### L839 — Stylesheet transform cascade and transform-box reference variants (2026-12-17)

Added `TestNestedSVGViewportClipStylesheetTransformBoxVariants` to the existing `engine_viewport_test.go`. It compares stylesheet and inline declarations for `transform-box:view-box`, then verifies that `fill-box` produces a distinct raster result for deliberately asymmetric descendant geometry. The fixture keeps the same nested viewport and transform while changing only the CSS declaration source/reference box.

Status: **Implemented — unverified**. This adds authored regression coverage for stylesheet cascade parity and the fill-box/view-box distinction. It does not yet validate stroke-box geometry, CSS specificity/importance permutations, non-zero viewBox origins, meet/slice alignment, or exact browser pixel parity. Go tests, gofmt, compilation, vet, and browser/WPT comparisons have not been executed.

References:
- SVG 2 Coordinate Systems, Transformations and Units: https://www.w3.org/TR/SVG2/coords.html
- SVG 2 Styling: https://www.w3.org/TR/SVG2/styling.html


### L840 — stroke-box and non-zero viewBox alignment matrix (2026-12-17)

Added `TestNestedSVGViewportClipStrokeBoxAndViewBoxAlignment` to the existing viewport test suite. It uses a non-zero viewBox origin, an asymmetric stroked shape, a rotated nested SVG, and a viewport whose aspect ratio differs from the viewBox. The regression compares fill-box/stroke-box, meet/slice, and all nine xMin/xMid/xMax × YMin/YMid/YMax meet alignments.

Status: **Implemented — unverified**. This is a conformance-oriented raster regression, not proof of browser parity. Distinct-raster assertions are intended to expose ignored transform reference boxes or alignment values. Go tests, gofmt, compilation, vet, and independent browser/WPT comparison have not been executed.

References:
- SVG 2 Coordinate Systems, Transformations and Units: https://www.w3.org/TR/SVG2/coords.html


### L841 — slice alignment and fractional negative ViewBox origin (2026-12-17)

Added `TestNestedSVGViewportSliceAlignmentWithFractionalNegativeViewBoxOrigin` to `engine_viewport_test.go`. The nested viewport uses `viewBox="-3.5 2.25 30 20"` and `preserveAspectRatio` slice. The test checks that xMin/xMid/xMax move content across horizontal overflow while YMin/YMid/YMax remain equivalent when there is no vertical overflow.

Status: **Implemented — unverified**. This extends the authored alignment matrix but does not replace execution of L838–L841. Go tests and browser/WPT comparison remain outstanding.


### L842 — slice vertical overflow and alignment (2026-12-17)

Added `TestNestedSVGViewportSliceVerticalAlignmentWithFractionalViewBoxOrigin` to the grouped viewport test file. Its nested viewport is wider than the tall viewBox ratio, producing vertical slice overflow. It checks YMin/YMid/YMax movement and confirms XMin/XMid/XMax remain equivalent where there is no horizontal overflow. The fixture retains a negative fractional ViewBox origin.

Status: **Implemented — unverified**. The test complements L841's horizontal-overflow case. Both are authored raster assertions; Go execution and browser/WPT parity remain outstanding.


### L843 — meet alignment with negative fractional ViewBox origin (2026-12-17)

Added `TestNestedSVGViewportMeetAlignmentWithFractionalNegativeViewBoxOrigin` to `engine_viewport_test.go`. The nested viewport leaves vertical meet slack while its ViewBox origin is negative and fractional. The test checks distinct YMin/YMid/YMax placement and equivalent X alignment where no horizontal slack exists.

Status: **Implemented — unverified**. The assertion is authored but not executed; browser/WPT pixel comparison remains outstanding.


### L844 — root/nested viewport raster parity (2026-12-17)

Added `TestNestedSVGViewportMappingMatchesRootViewportRaster` to the grouped viewport test file. It renders the same negative/fractional ViewBox content through a root SVG and a nested SVG viewport of identical dimensions, then compares every pixel in the nested viewport crop. Cases cover non-uniform `none`, representative `meet` alignments, and representative `slice` alignments.

Status: **Implemented — unverified**. This is a cross-path consistency regression, not an external browser conformance result.


### L845 — nested SVG default overflow and visible override (2026-12-17)

Added `TestNestedSVGViewportDefaultOverflowClipAndVisibleOverride` to `engine_viewport_test.go`. The fixture paints beyond the nested viewport's left edge and checks that omitted overflow and explicit `hidden` clip the outside pixel, while explicit `visible` exposes it. All three cases must still paint inside the viewport.

Status: **Implemented — unverified**. Confirm behavior against SVG browser references and execute the focused Go test before claiming conformance.


### L847 — Nested SVG viewport clip ordering with ancestor effects (2026-12-17)

Added `TestNestedSVGViewportClipComposesBeforeAncestorEffects` to the existing `engine_viewport_test.go` suite. For ancestor `clipPath`, alpha mask, and Gaussian filter cases, it compares the final raster of an overflowing child against an equivalent child whose geometry is already restricted to the nested viewport. The ancestor group also applies an affine transform. Equality is the key invariant: paint outside a nested SVG with `overflow:hidden` must not enter the ancestor effect input.

Status: **Regression authored — unverified**. The test has not been executed in this session, and no production change is claimed. If it fails, inspect viewport clip surface ordering and transform propagation before changing rendering code. Remaining L847 work includes broader non-zero viewBox-origin cases, error-path cleanup, effect-region boundaries, and browser/WPT comparison.

References:
- SVG 2 Coordinate Systems, Transformations and Units: https://www.w3.org/TR/SVG2/coords.html
- SVG 2 Clipping, Masking and Compositing: https://www.w3.org/TR/SVG2/render.html


L847 cascade follow-up: `TestNestedSVGViewportOverflowStylesheetCascade` now groups five stylesheet/inline/presentation-hint cascade scenarios in `engine_viewport_test.go`. Status: **Authored — unverified**. This is additional test intent, not evidence of passing CSS cascade conformance.


L847 non-zero viewBox follow-up: added `TestNestedSVGViewportClipWithNonZeroViewBoxOriginAndEffectRegions` to the shared viewport suite. It checks clipping with an offset viewBox and ancestor clipPath, mask, and bounded filter region. Status: **Authored — unverified**; Go execution and browser/WPT parity remain outstanding.


L847 visible-overflow interaction: `TestNestedSVGOverflowVisibleChangesAncestorFilterInput` now checks that explicit `overflow="visible"` changes the input seen by an ancestor Gaussian filter compared with `overflow="hidden"`. Status: **Authored — unverified**; raster execution is pending.


L847 resource-cleanup follow-up: `TestNestedSVGViewportClipSurfaceAndScopeUnwindAfterDescendantFailure` covers the nested SVG wrapper allocation path, descendant error propagation, temporary surface release, viewport-scope restoration, and a subsequent sibling render using the same budget. Status: **Authored — unverified**; execution and browser/WPT checks remain pending.


L847 combined filter/viewport failure path: `TestAncestorFilterFailureUnwindsNestedSVGViewportSurfaceAndScope` exercises nested viewport clipping inside an ancestor Gaussian-filter render, with a descendant error after intermediate surfaces are allocated. It asserts all temporary pixels are released, viewport width/height/origin are restored, and a later sibling matches fresh-budget rendering. Status: **Authored — unverified**; runtime and browser/WPT validation remain pending.


L847 filtered nested SVG viewport parity: fixed `applySVGFilter` to recognize the resolved nested viewport even when one or both dimensions are omitted, and to use the shared computed-overflow helper instead of treating every non-literal-`visible` value as clipping. Added a grouped regression covering width-only viewport default clipping, `overflow:initial`, and CSS `overflow:auto`. Status: **Implemented — unverified**; no runtime test result or browser conformance claim is made.


### L848 — CSS-transformed nested viewport clip before ancestor filter (2026-12-17)

Added `TestNestedSVGViewportCSSViewBoxTransformClipPrecedesAncestorFilter` to the existing `engine_viewport_test.go` suite. It combines a non-zero nested `viewBox` origin, CSS `transform-box:view-box`, percentage `transform-origin`, rotation, an ancestor translation, and an ancestor Gaussian filter. The overflowing child is compared pixel-for-pixel with an equivalent child pre-clipped to the nested viewport. This checks that the viewport clip follows the CSS-resolved transform and is applied before the ancestor filter samples its input.

Status: **Authored — unverified**. No Go test, formatting, compilation, vet, or browser/WPT comparison was run in this session. If the focused test fails, inspect the wrapper clip transform against the transform context used by descendant rendering before changing production code. Keep follow-up cases in `engine_viewport_test.go`.



### L849 — Non-commuting CSS transforms on nested viewport clips (2026-12-17)

Added `TestNestedSVGViewportCSSNonCommutingTransformListClipPrecedesAncestorFilter` to `engine_viewport_test.go`. It extends L848 with a CSS transform list containing translate, rotate, and skew, plus a non-commuting transformed ancestor and an ancestor Gaussian filter. A non-zero nested viewBox origin is retained; overflowing child geometry is compared pixel-for-pixel with its pre-clipped equivalent.

Status: **Authored — unverified**. The CSS transform-list parser and wrapper clip path have not been exercised by Go tests in this session. No production change or browser conformance claim is made. Keep related cases in the consolidated viewport test file.



### L850 — CSS length transform origin and all-edge viewport clipping (2026-12-17)

Added `TestNestedSVGViewportCSSLengthOriginClipsAllViewBoxEdgesBeforeAncestorFilter` to the existing viewport test suite. The fixture uses a negative fractional viewBox origin, an absolute CSS transform origin, rotation, a transformed ancestor, and an ancestor Gaussian filter. A rectangle overflowing all four viewport edges and corners is compared with its exact viewBox intersection.

Status: **Authored — unverified**. Go execution and browser/WPT comparison remain outstanding. The assertion is intentionally a clip-ordering invariant; it does not claim pixel-level browser conformance. Keep future viewport cases in `engine_viewport_test.go`.



### L851 — `<use>` symbol nested viewport clipping parity (2026-12-17)

Added `TestUseSymbolNestedViewportClipMatchesDirectSVGUnderAncestorTransform` to the existing `use_test.go` suite. A symbol instantiated through `<use>` is compared pixel-for-pixel with an equivalent directly rendered nested `<svg>`. Both use a non-zero fractional viewBox origin, non-uniform viewport scaling, content overflowing every viewport edge, and a transformed ancestor.

Status: **Authored — unverified**. No Go test, formatting, compilation, or browser/WPT comparison was run in this session. This test targets symbol viewport promotion and clip coordinate composition; it does not claim implementation correctness until executed.



### L852 — Referenced SVG `<use>` viewport overrides and nested clipping (2026-12-17)

Added `TestUseReferencedSVGNestedViewportClipMatchesDirectSVGWithDimensionOverrides` to `use_test.go`. It compares direct nested SVG rendering with `<use href="#...">` of an SVG resource whose intrinsic dimensions differ from the use instance dimensions. The fixture includes nested viewports, fractional/non-zero viewBox origins, overflow clipping, and a transformed ancestor.

Status: **Authored — unverified**. Runtime Go and browser/WPT checks remain outstanding.



### L853 — CSS custom-property percentage dimensions on referenced SVG instances (2026-12-17)

Added `TestUseReferencedSVGCSSVariablePercentageDimensionsMatchDirectSiblingViewports` to `use_test.go`. Two referenced SVG instances use custom-property-driven percentage dimensions, different positions, and distinct host paints. Their output is compared with direct nested SVG viewports using the equivalent concrete dimensions under a transformed ancestor. The second sibling also checks that the first instance's viewport scope does not leak.

Status: **Authored — unverified**. Go execution and browser/WPT comparison remain outstanding.



### L854 — Invalid custom-property dimensions on referenced SVG instances (2026-12-17)

Added `TestUseReferencedSVGInvalidCustomPropertyDimensionsRestoreSiblingViewport` to `use_test.go`. A referenced SVG with intrinsic dimensions is instantiated once with cyclic/missing custom-property width and height declarations and once as a following explicitly sized sibling. The invalid instance is compared with the no-override intrinsic-size baseline to verify computed-value fallback and sibling viewport isolation.

Status: **Authored — unverified**. Go execution and browser/WPT comparison remain outstanding.



### L855 — Referenced SVG overflow cascade and clipping parity (2026-12-17)

Added `TestUseReferencedSVGOverflowCascadeMatchesDirectNestedSVG` to `use_test.go`. Table-driven cases compare direct nested SVG rendering with referenced SVG `<use>` rendering for stylesheet-over-presentation-attribute and inline-over-stylesheet precedence, covering both visible and hidden overflow. Pixel parity and pixels outside the viewport are checked.

Status: **Authored — unverified**. No Go test, formatting, compilation, or browser/WPT comparison was run.



### L856 — CSS-wide overflow values on referenced SVG instances (2026-12-17)

Added `TestUseReferencedSVGOverflowCSSWideKeywordsMatchDirectNestedSVG` to `use_test.go`. The table covers `inherit` with visible and hidden parent contexts, `initial`, `unset`, and `revert`, comparing direct nested SVG and referenced SVG instance pixels under matching cascade contexts.

Status: **Authored — unverified**. Runtime Go and browser/WPT checks remain outstanding; keyword support and expected semantics must be confirmed by execution.



### L857 — Nested referenced SVG overflow scopes (2026-12-17)

Added `TestUseReferencedSVGNestedOverflowScopesComposeIndependently` to `use_test.go`. Four combinations exercise visible/hidden overflow on the referenced outer SVG and its nested child SVG. Direct nested SVG and `<use>` instances are compared pixel-for-pixel, with additional checks at pixels outside the inner and outer viewport boundaries.

Status: **Authored — unverified**. No Go execution, formatting, compilation, or browser/WPT comparison was run.



### L858 — Transformed nested overflow scopes and sibling isolation (2026-12-17)

Added two consolidated tests to `use_test.go`:

- `TestUseReferencedSVGNestedOverflowScopesUnderTransformsMatchDirectSVG`: direct-versus-`<use>` pixel parity for nested viewports with fractional, non-zero viewBox origins, fractional viewport dimensions, and rotation, scaling, or skew transforms across four outer/inner overflow combinations.
- `TestUseReferencedSVGSiblingOverflowPoliciesRemainIsolated`: sibling referenced SVG instances with distinct visible/hidden overflow policies and different placements/transforms, with boundary-pixel assertions intended to detect leaked clip state.

Status: **Authored — unverified**. No Go tests, formatting, compilation, or browser/WPT comparison were run. Pixel sample coordinates in the sibling-isolation test require runtime confirmation.



### L859 — Descendant clipPath intersecting nested SVG overflow (2026-12-17)

Added `TestUseReferencedSVGClipPathIntersectsNestedViewportOverflow` to `use_test.go`. The test compares direct nested-SVG rendering with referenced-SVG `<use>` rendering. A user-space clipPath extends beyond the nested SVG viewport; the viewport's `overflow:hidden` must still remove paint outside that viewport. Pixel parity is checked across the direct and instantiated regions, with explicit inside/outside boundary probes.

Status: **Authored — unverified**. L857–L859 still require Go execution, gofmt, compilation, vet, and browser/WPT comparison. Source inspection confirms the intended L857 sample-coordinate relationships, but does not replace runtime validation. No global SVG coverage percentage is claimed.


### L860 — Referenced-root and use-host clipPath scopes (2026-12-17)

Added TestUseReferencedRootAndHostClipPathScopes to use_test.go. The test covers clip-path on a referenced group root and independently on the use host. Distinct colors and boundary pixels verify that each clip applies to its own instance scope.

Status: **Authored — unverified**. Source inspection confirms the two processing paths, but runtime execution, formatting, compilation, and browser/WPT comparison are still required. No global coverage percentage is claimed.


### L861 — Intersection of referenced-root and use-host clip paths (2026-12-17)

Added TestUseReferencedRootAndHostClipPathsIntersect to use_test.go. It verifies that the root clip region [0,6) and host clip region [3,8) combine as an intersection after the use offset, using pixels outside each individual clip and inside the overlap.

Status: **Authored — unverified**. Runtime execution, formatting, compilation, and browser/WPT comparison remain outstanding.


### L862 — Transformed use-host clip intersection (2026-12-17)

Added TestTransformedUseReferencedRootAndHostClipPathsIntersect to use_test.go. The test checks a translated use host with independent referenced-root and host userSpaceOnUse clips; the expected intersection moves to global x=[53,56).

Status: **Authored — unverified**. Runtime execution, formatting, compilation, and browser/WPT comparison remain outstanding.


### L863 — Scaled use-host clip intersection (2026-12-17)

Added TestScaledUseReferencedRootAndHostClipPathsIntersect to use_test.go. The test applies translate(5 0) scale(2) to the use host and checks the transformed intersection of referenced-root and host userSpaceOnUse clips at global x=[101,107).

Status: **Authored — unverified**. The prior L862 GitHub Actions Go run failed, but no job-step details or artifacts were retrievable; the failure cause is unknown. No local execution or browser comparison is claimed.


### L875 — clipPath child union order independence (2026-12-17)

Added `TestUseClipPathChildSilhouetteUnionIsOrderIndependent` to the existing `use_test.go`. It renders the same mixed child set in both sibling orders, compares every output pixel, and checks the clipped child, the overlap, the independent sibling extension, and the exterior. This covers the OR-combination invariant without creating another test file.

Status: **Authored — unverified**. No Go execution, formatting, compilation, vet, or browser/WPT comparison is claimed. The accumulated L869–L875 clipPath cases remain unverified until executable validation is available.

Next L876: extend per-child clipping to transformed clipPath children and non-default `clipPathUnits`, while retaining order permutation and overlap checks in `use_test.go`. Prefer a compact table-driven matrix and change renderer code only after a reproducible mismatch.


### L876 — Transformed objectBoundingBox clipPath children (2026-12-17)

Added `TestUseObjectBoundingBoxClipChildTransformMatchesResolvedGeometry` to the existing `use_test.go`. The test compares a normalized clipPath child carrying a translation transform with an equivalent child whose geometry is explicitly translated. Both clips are applied to the same referenced target through `<use>`; full-raster parity and inside/outside samples check the result.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, or browser/WPT comparison is claimed. In particular, the expected transform ordering in objectBoundingBox coordinates still needs runtime and browser confirmation.

Next L877: add a compact userSpaceOnUse counterpart with a transformed clipPath child, non-zero target placement, and a transformed `<use>` host. Compare transformed geometry with an explicitly resolved equivalent and keep all cases in `use_test.go`.


### L877 — Transformed userSpaceOnUse clipPath children (2026-12-17)

Added `TestUseUserSpaceOnUseClipChildTransformMatchesResolvedGeometry` to the existing `use_test.go`. It compares a translated clipPath child with an equivalent explicitly shifted rectangle, using `clipPathUnits="userSpaceOnUse"`. The referencing `<use>` also has non-zero x/y placement and its own transform; full-raster parity and targeted visible/transparent probes are included.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, or browser/WPT comparison is claimed. The exact transform/clip coordinate ordering still requires runtime and browser confirmation.

Next L878: add a focused regression for the interaction of non-zero viewBox/user-space origin and clip child transforms, retaining the explicit-geometry parity approach in `use_test.go`.


### L878 — userSpaceOnUse clip with non-zero viewBox origin (2026-12-17)

Added `TestUseUserSpaceOnUseClipChildTransformWithNonZeroViewBoxOrigin` to `use_test.go`. The fixture uses a non-zero viewBox origin, a transformed userSpaceOnUse clip child, and a positioned/transformed `<use>` host. It compares the transformed child with explicitly resolved geometry across the full raster and checks that the fixture produces a non-empty, genuinely clipped result.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, or browser/WPT comparison is claimed. The visible-pixel bound and exact coordinate mapping must be confirmed when the test can be run.

Next L879: cover composition of a child-local clipPath with the clipPath applied to the `<use>` host, including non-zero viewBox origin where practical. Keep tests in `use_test.go` and compare composed output with a carefully constructed reference.


### L879 — Child-local and <use>-host clip composition (2026-12-17)

Added `TestUseChildLocalAndHostClipPathsComposeByIntersection` to `use_test.go`. A referenced target has a child-local clipPath and the `<use>` host has a separate clipPath. The combined raster is compared against a reference rectangle representing the geometric intersection; probes cover the intersection, each clip's exclusive area, and the exterior.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, or browser/WPT comparison is claimed. The fixture's actual renderer semantics and pixel assertions still require execution and independent browser confirmation.

Next L880: test clip state isolation across multiple sibling `<use>` instances referencing the same target with different host clipPaths. Verify that each instance receives only its own clipping state and compare with independently rendered references.


### L880 — Sibling <use> host clip-state isolation (2026-12-17)

Added `TestUseSiblingInstancesKeepHostClipStateIsolated` to `use_test.go`. Two sibling `<use>` elements reference the same target but use distinct userSpaceOnUse host clipPaths. The combined raster is compared pixel-by-pixel with explicit independently clipped rectangles; probes check each instance's own clipped region, its unclipped remainder, and the gap.

Status: **Authored — unverified**. No Go execution, compilation, gofmt, or browser/WPT comparison is claimed.

Next L881: extend instance-isolation coverage to transformed and translated sibling `<use>` hosts, ensuring each clip remains associated with the correct instance coordinate system.


### L881 — Transformed sibling <use> clip-state isolation (2026-12-17)

Added `TestUseTransformedSiblingInstancesKeepClipStateIsolated` to `use_test.go`. Two sibling instances share one referenced target but use distinct userSpaceOnUse clipPaths and different host transforms (translation and rotation). The combined raster is compared pixel-by-pixel with explicit rectangles carrying the corresponding transforms and clips; the fixture also requires non-empty output.

Status: **Authored — unverified**. No Go execution, compilation, formatting, or browser/WPT comparison is claimed.

Next L882: cover nested transforms on both the referenced target and each `<use>` host while retaining distinct clip geometry; compare against explicitly flattened reference geometry.


### L882 — Nested target and <use>-host transforms with clip isolation (2026-12-17)

Added `TestUseNestedTargetAndHostTransformsPreserveClipIsolation` to `use_test.go`. The referenced target contains nested group transforms; two `<use>` instances apply distinct host transforms and distinct userSpaceOnUse clips. The combined raster is compared pixel-by-pixel with explicit target clones under equivalent host transforms and clips, and empty output is rejected.

Status: **Authored — unverified**. No Go execution, compilation, formatting, or browser/WPT comparison is claimed.

Next L883: exercise nested target/host transforms when the target contains its own child-local clipPath, so clip composition is tested across both instance and referenced-content coordinate contexts.


### L883 — Target-local and host clip composition under transforms (2026-12-17)

Added `TestUseTransformedInstancesComposeTargetLocalAndHostClips` to `use_test.go`. A transformed referenced target contains a child rectangle with its own userSpaceOnUse clipPath; two transformed sibling `<use>` hosts apply distinct host clipPaths. The combined raster is compared pixel-by-pixel with an explicitly expanded target tree that preserves both clipping levels, and empty output is rejected.

Status: **Authored — unverified**. No Go execution, compilation, formatting, or browser/WPT comparison is claimed.

Next L884: add targeted probes for the child-local-only and host-only regions in this nested transformed fixture, ensuring the test detects missing either clipping level rather than relying only on raster parity.


### L884 — Targeted nested clip intersection probes (2026-12-17)

Strengthened `TestUseTransformedInstancesComposeTargetLocalAndHostClips` in `use_test.go`. The first host clip now deliberately extends beyond the transformed child-local clip in one direction and excludes part of the child-local region in the other. Added pixel probes for the intersection, child-local-only area, host-only area, and exterior. The explicit expanded-reference raster comparison remains in place.

Status: **Authored — unverified**. No Go execution, compilation, formatting, or browser/WPT comparison is claimed. Probe coordinates and renderer coordinate-space behavior require runtime confirmation.

Next L885: exercise the same nested clip intersection with objectBoundingBox clipPathUnits on the referenced child and userSpaceOnUse on the <use> host, including a non-origin target bounding box.


### L885 — Mixed-unit nested clip composition through `<use>` (2026-12-17)

Added `TestUseObjectBoundingBoxChildClipIntersectsUserSpaceHostClip` to the existing `use_test.go`. A child rectangle with a non-origin bounding box is clipped using `clipPathUnits="objectBoundingBox"`; the referencing `<use>` host applies a separate `userSpaceOnUse` clip. The test compares the complete raster against an explicitly expanded reference and probes the intersection, child-only area, host-only area, and exterior.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, or browser/WPT comparison is claimed. The non-origin bounding-box normalization and user-space host coordinate mapping still require runtime validation.

Next L886: extend the mixed-unit child/host clip composition to a transformed and positioned `<use>` host, retaining the non-origin target bounds and explicit expanded-reference parity. Keep the case in `use_test.go` and avoid production changes unless a reproducible mismatch is confirmed.


### L886 — Positioned and transformed mixed-unit clipping through `<use>` (2026-12-17)

Added `TestUsePositionedTransformedMixedUnitChildAndHostClips` to the existing `use_test.go`. The referenced child uses a non-origin objectBoundingBox clip; the `<use>` instance combines x/y placement with a translate transform and applies a separate userSpaceOnUse host clip. The complete raster is compared with an explicitly flattened reference, with probes for the transformed intersection, child-only region, host-only region, and exterior.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, or browser/WPT comparison is claimed. The interaction between x/y placement, transform, and host clip coordinate mapping requires runtime validation.

Next L887: extend the same mixed-unit clip composition to a transformed target subtree (not only a transformed `<use>` host), retaining non-origin bounding-box normalization and explicit-reference comparison. Keep the test in `use_test.go`; only change production code after a reproducible, independently confirmed mismatch.


### L887 — Transformed referenced target with mixed-unit clips (2026-12-17)

Added `TestUseTransformedTargetPreservesMixedUnitChildAndHostClips` to `use_test.go`. The referenced target subtree has its own translate/scale transform; its child uses an objectBoundingBox clip and the positioned/transformed `<use>` host applies a separate userSpaceOnUse clip. The full raster is compared with an explicitly expanded reference preserving both transform levels, with probes for the intersection, child-only region, host-only region, and exterior.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, or browser/WPT comparison is claimed. Bounding-box computation relative to the transformed target subtree and the order of target/instance transforms require runtime validation.

Next L888: exercise mixed-unit clipping with multiple transformed sibling `<use>` instances sharing the same transformed target but carrying different host clips; assert instance isolation and compare against independently expanded references. Keep cases in `use_test.go`.


### L888 — Sibling `<use>` instances isolate mixed-unit clip state (2026-12-17)

Added `TestUseSiblingInstancesIsolateMixedUnitHostClips` to `use_test.go`. Two sibling instances share one transformed target subtree and its non-origin objectBoundingBox child clip, while each host has a distinct userSpaceOnUse clip and placement. The combined raster is compared pixel-by-pixel with two independently expanded references; probes cover each instance's intersection, host-only edge, and the gap between host clips.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, or browser/WPT comparison is claimed. The test's explicit expansion and pixel probes still require runtime validation of clip coordinate mapping and instance-state isolation.

Next L889: add a three-instance variant with a repeated host clip on non-adjacent instances and a distinct middle clip, checking that clip state is not retained or overwritten across traversal order. Keep the coverage in `use_test.go`.


### L889 — Repeated and distinct host clips across three sibling instances (2026-12-17)

Added `TestUseThreeSiblingInstancesPreserveRepeatedAndDistinctMixedUnitClips` to `use_test.go`. Three sibling `<use>` instances share one transformed target and its objectBoundingBox child clip. The first and third instances reuse the same userSpaceOnUse host clip, while the middle instance uses a distinct clip. The combined raster is compared against three independently expanded references; probes check all three painted instances and the gaps between them.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, or browser/WPT comparison is claimed. Runtime validation is still required for host clip coordinate mapping and traversal-order isolation.

Next L890: add non-commuting rotation/translation transforms to sibling instances while retaining the repeated/distinct host clip pattern; compare with references using the equivalent transform lists and keep targeted pixel probes.


### L890 — Non-commuting transforms across sibling mixed-unit clip instances (2026-12-17)

Added `TestUseSiblingMixedUnitClipsWithNonCommutingHostTransforms` to `use_test.go`. Three sibling instances share a transformed target and objectBoundingBox child clip. Their hosts use translation-plus-rotation transform lists; the first and third reuse one userSpaceOnUse clip while the middle uses a distinct clip. The combined raster is compared pixel-by-pixel with explicit expanded references, checks for non-empty output, and probes each instance and the gaps between them.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, or browser/WPT comparison is claimed. Pixel probe locations and transform/clip coordinate mapping require runtime validation.

Next L891: vary transform-list order on otherwise equivalent sibling instances and compare each result with a reference whose matrix composition is explicitly arranged to test SVG transform-list ordering. Keep mixed-unit child/host clipping and instance isolation in the fixture.


### L891 — Transform-list order with mixed-unit clipping on `<use>` (2026-12-17)

Added `TestUseTransformListOrderPreservesMixedUnitClipGeometry` to `use_test.go`. Two instances share a transformed target with an objectBoundingBox child clip and use translation/rotation lists in opposite orders. The complete raster is compared with explicit references preserving each list order; non-empty output is required in both instance regions.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, or browser/WPT comparison is claimed. The test checks reference parity and both painted regions; exact transform-list semantics still require runtime and independent-renderer validation.

Next L892: strengthen transform-order coverage with non-zero rotation centers and host-specific userSpaceOnUse clips, checking that the host clip follows the correct instance coordinate system and does not collapse to a shared/global region.


### L892 — Non-zero rotation centers and instance-local host clips (2026-12-17)

Added `TestUseNonZeroRotationCentersKeepHostClipsInstanceLocal` to `use_test.go`. Two sibling instances share a scaled target and objectBoundingBox child clip, but use different non-zero-center rotations and distinct userSpaceOnUse host clips. The complete raster is compared against explicit expanded references preserving each transform and clip; both instance regions must contain painted pixels.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, or browser/WPT comparison is claimed. The test still requires runtime validation of userSpaceOnUse clip coordinate mapping under non-zero-center rotation.

Next L893: combine non-zero-center rotation with transform-list order differences across sibling instances, retaining distinct host clips and the shared objectBoundingBox child clip. Compare explicit references and add boundary-focused probes for each transformed clip.


### L893 — Rotation centers and transform-list order with instance-local clips (2026-12-17)

Added `TestUseRotationCentersAndTransformOrderKeepMixedUnitClipsAligned` to `use_test.go`. Two sibling instances share a scaled target and objectBoundingBox child clip, but use different userSpaceOnUse host clips. Their host transform lists use different orders and non-zero rotation centers. The full raster is compared with explicit references preserving each list and center; both instance regions must paint.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, or browser/WPT comparison is claimed. Runtime and independent-renderer checks are needed to validate transformed host-clip coordinate mapping and the selected visible regions.

Next L894: extend the same fixture to three sibling instances, reuse the first host clip on the third instance, and retain a distinct middle clip while varying rotation centers and transform-list order. Check for traversal-order state leakage and compare full rasters with explicit references.


### L894 — Three rotated sibling instances with repeated/distinct host clips (2026-12-17)

Added `TestUseThreeSiblingRotationTransformsIsolateRepeatedHostClip` to `use_test.go`. Three sibling instances share one scaled target and objectBoundingBox child clip. The first and third reuse one userSpaceOnUse host clip; the middle uses a distinct host clip. Each instance has a non-zero rotation center and differing transform-list order. The complete raster is compared with three explicit expanded references, and each instance region must contain painted pixels.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, or browser/WPT comparison is claimed. Runtime validation is required for clip coordinate mapping, transformed bounds, and the instance-region probes.

Next L895: test nested `<use>` instances where a referenced target itself contains a `<use>`, preserving mixed-unit child and host clips across both instance levels. Compare with a fully expanded reference and check that inner and outer host clips intersect without leaking between sibling branches.


### L895 — Nested `<use>` with inner/outer mixed-unit clip intersections (2026-12-17)

Added `TestNestedUseKeepsInnerOuterMixedUnitClipsIsolated` to `use_test.go`. An outer target contains an inner `<use>`; the leaf geometry has an objectBoundingBox clip, the inner instance has a userSpaceOnUse host clip, and two outer sibling instances have distinct userSpaceOnUse clips. The complete raster is compared with a fully expanded reference, and both sibling branches must paint.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, or browser/WPT comparison is claimed. Nested `<use>` viewport/coordinate semantics and host clip mapping require runtime and independent-renderer validation.

Next L896: deepen nested-instance coverage by giving the inner `<use>` its own non-zero-center transform and making the outer sibling instances use different transform-list orders. Preserve separate inner/outer clips and compare full rasters against references that explicitly preserve the transform nesting.


### L896 — Nested inner rotation and outer transform-list order (2026-12-17)

Added `TestNestedUseInnerRotationAndOuterTransformOrderPreserveClips` to `use_test.go`. The inner `<use>` applies a non-zero-center rotation and its own userSpaceOnUse clip. Two outer sibling instances use different transform-list orders and distinct userSpaceOnUse clips. The leaf geometry retains its objectBoundingBox clip. The full raster is compared against explicitly nested expanded references, and both branches must paint.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, or browser/WPT comparison is claimed. Nested transform composition and host-clip coordinate mapping require runtime and independent-renderer validation.

Next L897: add a third outer sibling branch that reuses the first branch's outer clip while retaining its own transform list and non-zero rotation center. Verify that the repeated clip does not inherit stale transforms or clip state from the middle branch; compare full rasters and per-branch painted regions.


### L897 — Three nested branches with repeated outer host clip (2026-12-17)

Added `TestNestedUseThreeOuterBranchesReuseHostClipWithoutStateLeak` to `use_test.go`. Three outer sibling instances share a middle target containing a transformed inner `<use>`; the leaf retains an objectBoundingBox clip and the inner instance retains its userSpaceOnUse clip. The first and third outer branches reuse one host clip, while the middle branch uses a distinct clip and a different transform-list order. The complete raster is compared against explicit nested references, and each branch must paint.

Status: **Authored — unverified**. No Go execution, gofmt, compilation, vet, or browser/WPT comparison is claimed. Runtime and independent-renderer validation is required for nested transform composition, repeated clip reuse, and branch probes.

Next L898: add a nested three-branch fixture where the inner `<use>` target itself has a non-zero-center transform and each outer branch also applies a non-zero-center rotation. Vary the outer transform-list order, retain repeated/distinct host clips, and compare the complete raster with explicitly expanded references.


### L906 — Fractional nested viewport placement through use (2026-12-17)

Added TestNestedUseFractionalViewportPlacementMatchesExplicitExpansion to use_test.go. Two use instances combine fractional instance offsets and fractional referenced nested SVG viewport placement/dimensions, distinct fractional viewBox origins, and non-uniform viewport scaling. Oversized child geometry exercises implicit viewport clipping. The test compares full rasters with an explicitly expanded nested-SVG reference, checks that both instances paint, and probes exterior pixels around the fractional viewport bounds.

Status: **Authored — unverified**. No local Go execution, formatting, compilation, vet, browser/WPT, or independent-renderer validation is claimed. The same-renderer expansion is a regression oracle only; edge rounding and expected boundary pixels remain unverified.

Next L907: independently validate default nested viewport overflow and the L905/L906 implicit clipping boundaries, including fractional placement and raster rounding. Keep related use viewport cases consolidated in use_test.go; production changes require an independently reproducible normative mismatch.


### L907 — Nested SVG viewport overflow defaults and CSS overrides through use (2026-12-17)

Added TestUseNestedSVGViewportOverflowDefaultAndCSSOverrides to use_test.go. The table-driven cases cover omitted overflow, hidden, clip, scroll, visible, initial, unset, auto, and CSS declarations for visible/hidden. Oversized child geometry crosses both nested viewport edges; pixel samples check interior painting and overflow visibility/clipping without explicit clipPath geometry.

Status: **Authored — unverified**. No local Go execution, gofmt, compilation, vet, browser/WPT, or independent-renderer comparison is claimed. This is authored implementation regression coverage, not independent proof of SVG overflow conformance. L905/L906 implicit viewport clipping and fractional raster edges remain outstanding for independent comparison.

Previous L908 checklist (completed below): establish a browser/independent-renderer comparison harness and compare the L905/L906 cases plus the L907 overflow matrix. Record exact renderer versions and differences; retain related tests in use_test.go.


### L908 — Computed overflow inheritance and CSS custom-property resolution (2026-12-17)

Added TestUseNestedSVGViewportOverflowComputedValueResolution to use_test.go. The table-driven cases cover inherit from parent groups with visible/hidden overflow, custom-property substitution to hidden, var() fallback to visible, and unresolved var() using the initial value. Oversized child geometry crosses the nested viewport edges; inside/outside pixel samples exercise the computed clipping behavior through a use instance.

Status: **Authored — unverified**. No local Go execution, gofmt, compilation, vet, browser/WPT, or independent-renderer comparison is claimed. L905/L906 edge behavior and L907/L908 overflow expectations remain outstanding for independent validation. No separate harness or new dependency was added; the repository search did not identify an existing Playwright, chromedp, resvg, or librsvg harness.

Next L909: compare L905–L908 fixtures against a named browser or independent SVG renderer; record version, dimensions, and exact pixel differences. Keep related cases in use_test.go.



### L909 — Independent nested viewport validation attempt (blocked) (2026-12-17)

An independent browser/reference-renderer comparison of L905–L908 could not be run in the current environment. Repository searches for Playwright, chromedp, resvg, librsvg, reference-renderer, and golden-image infrastructure did not identify a usable harness. The available GitHub connector supports repository inspection and metadata operations, not execution of the Go test package or SVG rasterization. An Actions endpoint inspection was rejected by the connector allowlist; this does not establish that no workflow exists.

No independent renderer output, pixel diff, Go test result, formatting result, compilation result, or vet result is claimed. L905–L908 remain **Authored — unverified**. The same-renderer explicit expansion remains only a regression oracle.

L909 status: **Blocked — environment/tooling**. Next: begin S0 clause-level protocol inventory, explicitly define denominator/exclusions/evidence states, map clauses to implementation and tests, then select a bounded high-impact gap. Do not publish an overall coverage percentage before that inventory is defined.


## S0 — Coverage denominator and evidence policy (2026-12-17)

This inventory adopts a **static-rendering, SVG 1.1 Second Edition** baseline for any future percentage. SVG 2 additions are tracked separately and must never be mixed into the SVG 1.1 denominator. The denominator is not the number of elements, parser branches, tests, or rows in the high-level module table. It is the count of atomic, applicable normative requirements after clause-level decomposition.

### Inclusion and exclusion rules

- Include normative SVG 1.1 requirements that affect parsing, static visual output, supported resource composition, error handling, or bounded processing of a static document.
- Split a specification paragraph into separate requirements when it defines independently observable behaviors (for example, defaulting, coordinate mapping, clipping, and invalid-value handling).
- Exclude animation timelines, scripting, event dispatch, DOM interaction, and browser layout/runtime behavior because this library is a static renderer; list them as out of scope, not as implemented.
- Exclude external document/network loading and external filesystem access from the supported profile; track them as intentionally unsupported.
- Exclude non-normative examples, authoring advice, and implementation suggestions from the denominator.
- Track SVG 2-only behavior in a separate ledger with its own denominator; do not use it to inflate or reduce SVG 1.1 coverage.
- Record partial support at the atomic-requirement level. A parser acceptance test alone is not visual-rendering evidence.

### Evidence states

Each atomic requirement must have exactly one current state:
- **Unassessed** — not yet mapped to implementation/tests.
- **Unsupported (intentional)** — explicitly outside the documented static profile.
- **Unsupported (gap)** — applicable requirement not implemented.
- **Implemented — source only** — implementation path identified, but no adequate regression evidence.
- **Authored — unverified** — regression exists but has not been executed.
- **Executed — local** — focused tests executed successfully in a recorded environment.
- **Compared — independent** — executed output compared with a named independent implementation and recorded tolerance/differences.
- **Accepted** — normative behavior, implementation, focused regression, failure/boundary behavior, and required validation evidence are all recorded.

A requirement may advance only when its evidence is attached. Same-renderer explicit expansion is useful regression evidence but never satisfies the independent-comparison state. A failed or unavailable test run does not advance evidence state.

### Percentage rule

Do not publish a numeric percentage yet. Once the clause ledger is complete, publish separate figures for (1) accepted requirements, (2) partially evidenced requirements, and (3) unsupported applicable requirements, each divided by the fixed applicable SVG 1.1 static-rendering denominator. Report intentional exclusions separately. Never count unassessed requirements as supported.

### S0 next actions

1. Create the atomic clause ledger with specification section, requirement ID, applicability, implementation symbols/files, regression locations, evidence state, and open gaps.
2. Audit each major SVG module against the chosen SVG 1.1 Second Edition sections and record exclusions explicitly.
3. Resolve ambiguous applicability before counting requirements; preserve a change log when the denominator changes.
4. Select the first bounded clause cluster only after its source/test mapping is complete.


## L911 — Initial clause-level traceability slice (2026-12-17)

The first partial atomic ledger is now maintained in [SVG11_STATIC_CLAUSE_LEDGER.md](SVG11_STATIC_CLAUSE_LEDGER.md). It maps initial requirements for XML/document structure and namespaces, viewport/viewBox/preserveAspectRatio, transforms, path grammar, basic shapes, and absolute physical lengths to source functions and existing regression files.

This is not the full denominator and does not support a global percentage. Every mapped row remains **Authored — unverified** until its test evidence is executed; independent visual comparison remains a separate state. The ledger explicitly calls out the need to reconcile SVG 1.1 normative behavior with SVG 2-specific implementation notes, including negative viewBox extents.


## L912 — Styling/presentation mapping expanded (2026-12-17)

[SVG11_STATIC_CLAUSE_LEDGER.md](SVG11_STATIC_CLAUSE_LEDGER.md) now includes an initial Chapter 6 source/test map for presentation attributes, inline style, embedded stylesheets, cascade, inheritance, display/visibility, paint/currentColor, and group opacity. CSS custom properties and cascade layers are explicitly separated as modern extensions rather than counted as SVG 1.1 baseline clauses.

The audit found an edition boundary that must remain visible: the implementation's presentation-attribute eligibility helper documents itself as an SVG 2 §6.6 matrix. It needs a separate SVG 1.1 crosswalk before any baseline coverage state is assigned. No implementation change or test execution is claimed; all mapped regressions remain **Authored — unverified**.


### L913 — Presentation inheritance and initial-value audit (2026-12-17)

Added a source-level property matrix to `docs/SVG11_STATIC_CLAUSE_LEDGER.md` and two focused regressions to the existing `paint_test.go`: `TestSVGPresentationPropertiesInheritComputedValues` and `TestSVGPresentationPropertiesInitialValueMatrix`. The audit covers inherited paint, stroke geometry, fill/clip rules, opacity subproperties, visibility, font size, and filter interpolation, and distinguishes non-inherited opacity/vector-effect. SVG 2-only extensions remain outside the SVG 1.1 baseline.

Evidence: **Authored — unverified**. No Go test, gofmt, compilation, vet, or independent-renderer comparison is claimed. This is a regression-coverage addition; no production behavior changed. The test remains in `paint_test.go` to avoid fragmenting the paint/style suite.

### L914 — CSS declaration recovery and duplicate order (2026-12-17)

Added `TestCSSDeclarationParsingRecoveryAndDuplicateOrder` to the existing `paint_test.go`. The focused matrix covers malformed declarations without a property/value separator, unknown properties, recovery of later valid declarations, and last-valid-declaration wins for both embedded stylesheet rules and inline style attributes. Pixel assertions verify the computed fill and stroke rather than parser internals.

Evidence: **Authored — unverified**. No Go test, gofmt, compilation, vet, or independent-renderer comparison is claimed. No production behavior changed.

### L915 — CSS importance and declaration source order (2026-12-17)

Added `TestCSSImportantDeclarationPriorityAndSourceOrder` to `paint_test.go`. It covers stylesheet and inline `!important` precedence over later normal declarations, later-source-order wins among equally important declarations, and malformed priority suffixes that must not be treated as `!important`.

Evidence: **Authored — unverified**. No Go test, gofmt, compilation, vet, or independent-renderer comparison is claimed. No production behavior changed; tests remain consolidated in `paint_test.go`.

### L916 — shorthand/longhand implementation boundary (2026-12-17)

Reviewed the computed-style path in `engine.go`: `styleFor` requests the renderer's supported properties individually through `styleProperty`; no general CSS shorthand expansion stage is present in this path. The current static-rendering implementation therefore must not claim shorthand-derived longhand coverage merely because the declaration parser can tokenize a declaration. Shorthand requirements remain explicit gaps where they apply to the SVG 1.1 static profile; modern CSS additions remain outside the baseline unless separately mapped.

Evidence: **Source audit only**. No production behavior changed and no test execution is claimed.

### L917 — embedded stylesheet rule recovery (2026-12-17)

Added `TestCSSStylesheetRecoversAfterUnsupportedAtRuleAndInvalidSelector` to the existing `color_test.go`. The regression covers unknown semicolon-form and block-form at-rules, plus an invalid selector rule, each followed by a valid SVG rule whose computed fill is checked at the rendered pixel.

Evidence: **Authored — unverified**. No Go test, gofmt, compilation, vet, or independent-renderer comparison is claimed. No production behavior changed. Selector-list error semantics and malformed/unclosed rule-block recovery remain separate questions.

### L918 — CSS 2.1 invalid selector-list semantics (2026-12-17)

Corrected `collectCSSRules` in `engine.go`: selector members are now validated as one rule-set selector list before any member is published. If namespace resolution, default-namespace application, or selector parsing fails for any member, the entire rule is discarded. Added `TestCSSInvalidSelectorInvalidatesWholeSelectorList` to `color_test.go`, where a valid `rect` selector is paired with an invalid selector and must not override an earlier valid rule.

Normative basis: CSS 2.1 §4.1.7 requires the whole selector statement to be ignored when any selector in the list is invalid. This is not the forgiving-list behavior of modern `:is()` / `:where()` constructs.

Evidence: **Authored — unverified**. No Go test, gofmt, compilation, vet, or independent-renderer comparison is claimed. Production code and a regression were committed together.

### L919 — namespace-qualified selector-list validation (2026-12-17)

Added `TestCSSNamespaceResolutionInvalidatesWholeSelectorList` to `color_test.go`. A declared SVG namespace selector is combined with a selector using an undeclared prefix; the rule must be discarded as a whole, leaving the earlier valid SVG rule in effect. This verifies that namespace resolution participates in the same all-or-nothing validation as selector parsing.

Evidence: **Authored — unverified**. No Go test, gofmt, compilation, vet, or independent-renderer comparison is claimed. Namespace selector support is tracked as a CSS Namespaces behavior and is not automatically counted as an SVG 1.1 baseline requirement.

### L920 — XML case-sensitive SVG type selectors (2026-12-17)

Added `TestSVGTypeSelectorsRemainXMLCaseSensitive` to `color_test.go`. The fixture places a lowercase SVG `rect` under competing lowercase and uppercase type-selector rules; only the exact-case selector may match. This keeps XML name matching separate from HTML's case-insensitive element-name behavior.

Evidence: **Authored — unverified**. No Go test, gofmt, compilation, vet, or independent-renderer comparison is claimed. No production behavior changed.

Next L921: audit namespace-qualified local-name matching for exact case, wildcard namespace/local-name combinations, and empty namespace selectors. Keep XML namespace identity and local-name matching separate; record any CSS Namespaces behavior that is outside the SVG 1.1 baseline.


## L943 progress — Symbol instance viewport overflow

Added a consolidated pixel regression in `nested_test.go` for a symbol instantiated through `use`. The fixture verifies that the symbol's `overflow:hidden` and `overflow:visible` values survive promotion to an SVG instance viewport and that the viewport edge follows the use-instance transform.

This is authored source-level coverage only. The test has not been executed, and this does not close marker viewport or Pattern tile clipping. `foreignObject` HTML layout and the legacy SVG 1.1 `clip` property remain unsupported. Keep the next implementation slice focused on marker and Pattern viewport clipping, then evaluate a shared transformed rectangular clipping scope against those existing paths.


### L944 — Marker and Pattern viewport clipping audit

The existing Marker renderer uses an isolated surface and transformed viewport compositing for hidden/scroll overflow, with visible/auto bypassing the viewport clip. Existing Marker tests cover CSS cascade, CSS-wide values, affine transforms, viewBox mapping, and Pattern-backed context paint. Pattern content is rasterized into tile-bounded surfaces; existing Pattern tests cover transformed positive/negative overflow, rotation, skew, and tile isolation. No duplicate tests or production changes were warranted in this audit.

This does not establish complete SVG 1.1 viewport coverage: image and foreignObject still need runtime support/coverage, and the legacy `clip` property remains unimplemented. Evidence remains **Authored — unverified**; tests have not been executed in this environment. Next: implement and test SVG 1.1 `clip:auto` and `clip:rect(...)` parsing/coordinate mapping, without conflating it with overflow clipping.


### L945 — SVG 1.1 clip value parser groundwork

Added a bounded parser and table-driven tests for `clip:auto` and `clip:rect(top, right, bottom, left)`, including per-side auto, unitless user coordinates, supported CSS length units, and malformed/non-finite rejection. This is parser-only groundwork and is **not yet connected to raster clipping**; do not count the legacy clip property as render-supported until coordinate resolution, transform composition, and pixel-level tests land. Evidence: Authored — unverified.


### L946 — nested SVG clip:rect() rendering

Nested `<svg>` now has computed-style handling for non-inherited `clip` and applies `rect()` in mapped user coordinates, composing it with element transforms and overflow clipping. CSS cascade and pixel-level regression cases were added. This is a partial implementation only; other SVG 1.1 applicable elements and independent `clip:auto` behavior remain open. Evidence: Authored — unverified.


### L947 — nested SVG clip:auto

Implemented the SVG 1.1 `clip:auto` viewport-bounds clip independently of `overflow:visible` and added a pixel regression for geometry overflowing all four edges. Scope remains nested `<svg>` only. Evidence: Authored — unverified.


### L948 — Marker clipping

Implemented SVG 1.1 `clip:auto` and `clip:rect()` for Marker instances in the Marker compositor, preserving Marker viewport mapping and overflow interaction. Added pixel tests for rect bounds and auto viewport clipping with visible overflow. This does not imply clip-property support for Pattern, Image, Symbol, or foreignObject. Evidence: Authored — unverified.


### L949 — Pattern clipping

Implemented Pattern tile masking for SVG 1.1 `clip:rect()` after content-coordinate mapping, including contextual tiles. Added regressions for repeated clipping and `clip:auto` tile bounds. This is Pattern-only coverage; Image, Symbol, and foreignObject are not covered. Evidence: Authored — unverified.


### L950 — SVG 1.1/2 image viewport clipping

Connected the legacy `clip` property to the image rendering path. The image element now resolves `clip:auto` to its local positioning viewport and resolves `clip:rect(top, right, bottom, left)` against that viewport before the image transform is applied. CSS custom-property substitution is performed before parsing; explicit `inherit` uses the parent's computed clip value, and an invalid-at-computed-value declaration falls back to the initial `auto` behavior.

Added grouped pixel regressions to the existing `image_element_test.go` for inline CSS property handling, explicit inheritance, a transformed `rect()` clip, and `clip:auto` with `overflow:visible`. The implementation remains **Authored — unverified**: Go tests, gofmt, compilation, vet, and independent-renderer comparison have not been run. Symbol instance behavior is tracked separately in L951; foreignObject remains open. No global coverage percentage is claimed.


### L951 — SVG 1.1 legacy clip on Symbol use instances

Added grouped pixel regressions in the existing `nested_test.go` for Symbol instances promoted to nested SVG viewports by `use`. The cases exercise `clip:rect()` in Symbol viewBox user coordinates and `clip:auto` at the instance viewport, with non-zero use x/y, explicit use width/height, and a transformed use host. The Symbol instance uses the existing nested-SVG viewport compositor; this increment adds focused conformance evidence rather than a second clipping implementation.

The Symbol's viewBox mapping and use placement are intentionally tested as separate coordinate stages. `refX`/`refY` are Marker attributes and are not part of Symbol placement. Evidence: **Authored — unverified**; no Go test execution, formatting, compilation, vet, or independent renderer comparison is claimed. foreignObject remains open.


### L952 — zero-sized foreignObject viewport behavior

The renderer now treats a `foreignObject` with a zero used width or height as non-rendering, so it contributes no content and does not abort otherwise valid SVG rendering. The used dimensions are resolved through the existing SVG geometry-property cascade and min/max sizing constraints. A positive-sized `foreignObject` still returns the explicit `ErrUnsupportedElement` result because this repository has no HTML fragment layout/raster backend; no HTML painting or foreignObject clip compositor is claimed.

Added grouped regressions to the existing `engine_viewport_test.go` for zero width, zero height, CSS geometry width zero, and the explicit positive-size unsupported boundary. Evidence: **Authored — unverified**; Go tests, formatting, compilation, vet, and independent-renderer comparison have not been run. This increment addresses the zero-size geometry rule only; L953 is now planned as a separate HTML foreign-content architecture stage before positive-size foreignObject clipping can be implemented honestly.


### L953 — ordered foreignObject fragment content capture

The XML parser now preserves ordered mixed content beneath SVG `foreignObject` nodes. Each fragment node records text runs and child-element references in source order, retaining namespace identity for XHTML descendants and nested SVG elements. This is parser groundwork only: it does not parse HTML error-recovery rules, compute HTML/CSS layout, paint text or boxes, or enable positive-size foreignObject rendering. The aggregate character-data budget for a foreignObject subtree is capped at 1 MiB and reuses the document's existing element-depth and element-count limits.

Added grouped parser regressions to the existing `engine_viewport_test.go` for text/element/text ordering, nested XHTML text, nested SVG namespace identity, and oversized fragment text rejection. Evidence: **Authored — unverified**; no Go tests, gofmt, compilation, vet, or independent-renderer comparison has been run. Positive-size foreignObject remains unsupported. Next L954: build a bounded XHTML fragment style/layout tree from the ordered content model, starting with namespace filtering and a small block/inline box subset.


### L954 — bounded XHTML layout-tree foundation

Added a layout-oriented foreign-content tree builder for SVG foreignObject. It accepts XHTML-namespace elements only, preserves ordered text/element children, classifies a small block-element set versus inline elements, retains a documented allowlist of inline style declarations, and represents nested SVG as an atomic layout item for later SVG rendering integration. The builder enforces 10,000 layout items, depth 128, 64 inline style declarations per element, and 16 KiB per inline style attribute. Active/embedding elements (script, style, iframe, object, embed, link, meta, base) and unsupported foreign namespaces are rejected. This is a structural layout model only: no line breaking, CSS cascade, font shaping, box geometry, painting, or positive-size foreignObject support is claimed.

Grouped tests in `engine_viewport_test.go` cover block/inline/text ordering, nested SVG identity, style allowlisting, style-size budget, unsupported namespace, and active-element rejection. Evidence: **Authored — unverified**; Go tests, gofmt, compilation, vet, and independent browser comparison have not run. Next L955: implement deterministic block/inline box construction and text-run wrapping on top of this bounded tree, still keeping positive-size foreignObject rendering disabled until raster composition is ready.


### L955 — deterministic foreignObject box-layout primitives (in progress)

Added a first bounded layout pass over the L954 tree. It constructs block boxes in source order, separates block children from inline/text runs, collapses ordinary HTML whitespace, supports explicit pre/pre-wrap line breaks, wraps text using a deterministic provisional advance estimate, and resolves a restricted set of non-negative absolute CSS lengths (unitless px, px, in, cm, mm, pt, pc). Basic margin/padding shorthand and longhand values, font-size, line-height, and white-space inputs are consumed. Layout viewport and aggregate extent are bounded, with a maximum of 4,096 generated lines.

This remains a layout primitive, not browser typography: glyph advances are provisional fixed estimates, font shaping and font fallback are absent, nested SVG layout currently fails explicitly, percentage/em/rem lengths and full CSS box sizing are not implemented, and no pixels are painted. Positive-size foreignObject rendering remains unsupported. Tests were authored in `engine_viewport_test.go`; evidence **Authored — unverified**. Next increment: improve inline run handling and style inheritance, implement bounded nested SVG surface integration, and validate geometry before considering renderer activation.


### L962 — planned foreignObject convex clip intersection

Next implementation increment: intersect the convex device-space polygons produced by L961, preserving rotated/skewed boundaries and bounding vertex growth. Tests will remain grouped in `engine_viewport_test.go`. This is planned geometry groundwork only; positive-sized foreignObject remains unsupported until a raster compositor consumes the clip polygon. No SVG-wide coverage percentage is claimed.


### L962 — foreignObject convex clip intersection (authored, unverified)

Added bounded Sutherland–Hodgman intersection for convex device-space polygons, accepting either winding and preserving transformed clip edges. Invalid/non-convex/non-finite polygons and excessive vertex counts are rejected; disjoint and zero-area intersections produce an empty result. Grouped tests are in `engine_viewport_test.go`. This is not yet a raster clipper and does not enable positive-sized foreignObject rendering. Go execution and browser comparison remain pending.


### L963 — foreignObject raster clip-mask groundwork (authored, unverified)

Added a bounds-clamped convex-polygon rasterizer producing an `image.Alpha` mask using pixel-center inclusion. Temporary mask pixels are charged to the shared surface budget and released by a callback; empty intersections allocate no pixels. Added an in-place premultiplied-RGBA mask application helper. Grouped tests cover rectangular and rotated masks, surface bounds, budget rejection, empty masks, and alpha application. The primitive is not yet connected to foreignObject painting, has binary rather than antialiased edges, and does not enable positive-size foreignObject rendering. Runtime tests and browser comparison remain pending.


### L964 — planned antialiased foreignObject clip masks

Improve L963's binary pixel-center mask with deterministic 4×4 subpixel coverage. Preserve polygon validation, destination bounds, empty-region fast paths, and temporary-pixel accounting. Group edge-coverage, winding, and budget regressions in engine_viewport_test.go. This remains raster groundwork; positive-size foreignObject rendering stays disabled pending full nested SVG/XHTML composition and opacity integration.


### L964 — antialiased foreignObject clip-mask coverage (authored, unverified)

Upgraded convex polygon mask rasterization from binary pixel-center inclusion to deterministic 4×4 supersampling and rounded 8-bit alpha coverage. Full interior and empty exterior samples remain exact; slanted edges receive fractional coverage. Either polygon winding produces identical coverage. Destination-bound clipping, empty-region short-circuiting, and temporary-pixel accounting are preserved. Grouped tests cover edge coverage, winding invariance, transformed bounds, and resource release. This is still an unintegrated raster primitive; positive-size foreignObject rendering remains unsupported.


### L965 — bounded foreignObject clip compositor boundary (authored, unverified)

Added a compositor helper that applies the L964 antialiased device-space polygon mask to an owned intermediate RGBA surface, clears all pixels outside mask bounds, and composites with validated group opacity. Temporary mask allocation is released on return; intermediate-surface allocation remains caller-owned. Grouped tests cover outside-mask clearing, clip plus opacity, mask budget release, and invalid opacity. The helper is not yet connected to foreignObject rendering; positive-size rendering remains unsupported.


### L966 — planned layout-to-compositor clip propagation

Add a bridge from foreignLayoutBox effective overflow clips to device-space convex polygons, intersecting inherited clips without collapsing transformed edges to axis-aligned bounds. Add a budget-owned intermediate RGBA surface allocation helper backed by the render-scoped pixel budget. Group regressions remain in engine_viewport_test.go. This is plumbing only; XHTML painting and positive-size foreignObject rendering remain unsupported.


### L966 — layout clip propagation and surface ownership (authored, unverified)

Added a layout-to-compositor helper that transforms a foreignLayoutBox effective overflow clip into a device-space quadrilateral and intersects it with an inherited convex polygon. Transformed edges are preserved; empty and disjoint clips short-circuit. Added a budget-owned intermediate RGBA allocation helper with an idempotent release callback. Grouped tests cover transformed/inherited clips, empty and invalid cases, and surface budget release. XHTML painting and nested SVG rendering remain unimplemented; positive-size foreignObject rendering remains unsupported.

### L967 — foreignObject paint-operation contract (planned, 2026-12-17)

L966's transformed clip propagation and budget-owned surface allocation are complete at source level. The next slice defines an ordered paint-operation model for XHTML box backgrounds, text runs, and isolated nested-SVG surfaces. It will preserve layout order, CSS-pixel geometry, inherited metrics, effective clip polygons, and explicit failure for operations not yet supported. Nested SVG must render into a budget-owned intermediate surface before clip/opacity composition. Positive-size foreignObject remains explicitly unsupported until the full pipeline is connected. Tests stay grouped in engine_viewport_test.go. No implementation or execution evidence is claimed for L967 yet.

### L967 progress — retain source identity for paint planning (2026-12-17)

The bounded foreign layout tree now retains the originating XML node for each XHTML element and nested SVG item. This preserves access to the original nested SVG subtree, attributes, IDs, and namespace identity for a later isolated render operation without flattening or reparsing markup. A grouped regression was added to engine_viewport_test.go to verify XHTML and nested-SVG source identity and retained SVG descendants. This is the first L967 bridge only: ordered paint-operation generation, XHTML box/text painting, nested-SVG surface rendering, and end-to-end composition remain open. Positive-size foreignObject remains explicitly unsupported. Evidence: **Authored — unverified**; no Go execution, gofmt, compilation, vet, or browser comparison is claimed.

L967 progress — layout now emits a bounded ordered sequence of box, completed text-line, and block-child paint items. The order preserves text before and after block descendants, rather than relying on separate line/child slices. The total operation count is bounded against existing layout-node and line limits. `engine_viewport_test.go` now covers the expected box/text/child/text sequence and text content. This is not yet a painter; background colors, text glyphs, and nested SVG are not rasterized. Positive-size foreignObject remains unsupported. Evidence: authored — unverified.

L967 follow-up: layout boxes retain the originating XML node and parsed inline-style declarations, making source attributes and supported box paint styles available through ordered box operations. The grouped test checks source identity, retained background-color style, and operation ownership. Raster painting remains unimplemented; positive-size foreignObject remains unsupported.

L968 progress — implemented a bounded XHTML box-background paint primitive using retained `background-color` styles, transformed box geometry, optional inherited convex clipping, antialiased coverage masks, and temporary-pixel budget accounting. Grouped tests cover painted and transparent pixels, clipping, invalid input, and mask-budget release. This primitive is not yet connected to the foreignObject traversal; no text glyphs or nested SVG rendering are enabled. Positive-size foreignObject remains unsupported. Evidence: authored — unverified.

L968 follow-up — introduced a source-order foreign layout paint traversal for supported box-background operations. It recursively visits child boxes, applies accumulated transformed clipping, and stages output in a shared-budget intermediate surface; unsupported text/unknown operations abort without mutating the destination. Grouped tests cover background traversal, rollback, and budget cleanup. This is not yet connected to the main SVG rendering pipeline. Positive-size foreignObject remains unsupported. Evidence: authored — unverified.

L969 groundwork: grouped tests now exercise transformed translucent box backgrounds and ensure invalid non-finite clips cannot mutate the destination during staged traversal. Text glyph rasterization remains unimplemented and explicitly rejected; this does not change positive-size foreignObject support status. Evidence: authored — unverified.


### L977 — bounded font-family input and backend evaluation (authored, unverified)

The XHTML font-family parser now enforces a 4 KiB total byte limit before rune conversion, a 256-byte limit per normalized family name, valid UTF-8, and the existing maximum of 16 families. Grouped regressions in `engine_viewport_test.go` cover oversized input, oversized names, and invalid UTF-8.

Evaluated `golang.org/x/image` as an optional Go backend candidate: BSD-3-Clause licensing and its SFNT/OpenType rasterization stack are suitable for a separately opt-in adapter, but the SFNT package warns it is not hardened against malicious/corrupt font inputs. It also does not provide browser-grade shaping, bidi, or system font discovery. No dependency or backend is added to the standard-library-only core. A future adapter must accept only explicitly supplied trusted font resources and enforce bounded bytes, glyph dimensions, pixels, and work. Text paint and positive-size foreignObject remain unsupported. Evidence: authored — unverified.


### L978 — caller-owned font resource boundary (authored, unverified)

Added an internal render-scoped font resource snapshot contract: maximum 16 resources, 8 MiB per font, 16 MiB aggregate, normalized family/weight/style descriptors, duplicate tuple rejection, and deep-copy ownership of source bytes. Grouped tests in `engine_viewport_test.go` cover mutation isolation, invalid descriptors, duplicates, and resource-count/per-resource/aggregate budgets.

No font bytes are parsed and no filesystem, network, or host font discovery occurs. The public API and standard-library-only root module remain unchanged. Text paint and positive-size foreignObject remain unsupported. Evidence: authored — unverified.


### L979 — optional TTF/OTF rasterizer prototype (authored, unverified)

Added a separate nested Go module, `adapters/ximage`, pinned to `golang.org/x/image v0.49.0`. Its explicit `OpenTrusted` API snapshots font bytes, serializes face access, rasterizes one glyph into an owned alpha mask, and enforces source/size/DPI/glyph limits. Tests cover a bundled Go font, glyph-mask detachment, kerning, invalid inputs, and lifecycle.

This adapter is not wired into the root renderer; the root module remains standard-library-only. Because upstream SFNT/OpenType parsing is not hardened against malicious input, only application-trusted font bytes are accepted. SVG-provided or otherwise untrusted font bytes must not be passed to it. No text paint or positive-size foreignObject support is claimed.

Compatibility: `adapters/ximage` requires Go 1.26.0 because its pinned upstream module does; the root renderer remains Go 1.23.0.


### L980 — public font adapter bridge (authored, unverified)

Added exported `FontResource`, `Glyph`, `FontFace`, and `FontProvider` contracts to the root package, plus an internal adapter to the existing foreignObject font abstractions. The isolated x/image adapter now implements the public interfaces and offers deterministic exact descriptor resolution over snapshotted caller-supplied resources, returning a fresh caller-owned face per match.

Bridge and provider lifecycle regressions are grouped in existing tests. This is API groundwork only: `Render(Options)` does not yet accept a provider, the adapter is not connected to the paint traversal, and positive-size foreignObject text remains unsupported. Evidence: authored — unverified.


### L981 — Render option and font-face lifetime (authored, unverified)

The public `Options.FontProvider` field now carries an opt-in provider into the render-scoped budget. Resolved faces registered through the bridge are owned by that render and closed in reverse acquisition order, including on failure/panic; the provider itself remains caller-owned. Tests cover cleanup ordering/idempotence and ordinary render acceptance.

This does not yet enable positive-size foreignObject: the render traversal still rejects HTML integration, and no face resolution or glyph paint is triggered from SVG content. Evidence: authored — unverified.


### L982 — glyph-backed foreign text line painter (authored, unverified)

The staging-tree painter can now resolve explicitly registered fonts per text run, measure glyph placements, parse supported text color, and composite masks at the CSS line baseline using the affine/clip primitive. Failures remain confined to the staging layer. Grouped tests cover pixel output and fail-closed behavior.

The outer SVG `foreignObject` branch still rejects positive-size integration before layout construction, so this painter is not yet reachable from ordinary SVG input. This is not a claim of foreignObject conformance. Font-size scaling/shaping/bidi are not implemented.

L982 follow-up: text-line painting now resolves the declared font-family list in order and supplies all available faces to per-glyph lookup, allowing missing glyphs to fall through to later registered families. The grouped paint test exercises an unavailable first family followed by a matching second family. Still authored and unverified; outer positive-size foreignObject traversal remains fail-closed.


### L983 — foreignObject text integration plan (planned, authored only)

The internal painter and ordered font-family fallback are not reachable from ordinary SVG input: positive-size foreignObject remains fail-closed. The next implementation phase is documented in [TEXT_LAYOUT_PLAN.md](TEXT_LAYOUT_PLAN.md): close viewport/transform/clip geometry, define the bounded XHTML computed-style contract, make font raster units explicit, then connect layout and paint transactionally with grouped end-to-end tests. No coverage percentage is inferred from these internal primitives; tests remain unverified until executed.


### L983 geometry groundwork (authored, unverified)

A helper now resolves foreignObject x/y/width/height against the active viewport/font context and validates finite bounded geometry. It is covered by grouped unit tests but is not called by the renderer; this does not change positive-size foreignObject support or SVG protocol coverage claims.


### L983 transformed viewport clip (authored, unverified)

A helper now transforms the foreignObject viewport quadrilateral into device space and intersects it with destination bounds. It preserves rotation/skew and handles zero-sized/off-surface rectangles. It is covered by grouped tests but is not connected to renderer traversal; inherited SVG clips and actual foreign content painting are still pending.


### L983 outer viewport paint boundary (authored, unverified)

The XHTML painter now accepts a device-space outer viewport polygon and intersects it with its per-box clips while painting to a staging surface. This prevents box backgrounds/glyph operations from escaping the foreignObject viewport. The entry point is not connected to normal SVG traversal, so positive-size foreignObject remains unsupported and coverage is unchanged.


### L983 inherited SVG text context (authored, unverified)

A bounded helper now transfers supported inherited text properties from the SVG host chain into the XHTML layout context, without copying SVG fill/stroke paint properties. It remains unconnected to ordinary SVG traversal, and font/device metric conversion is still pending; protocol coverage is unchanged.


### L983 affine device-font metrics (authored, unverified)

Added a helper to report the transformed CSS-em axis lengths and singular-scale bounds under the full affine matrix. It does not rasterize glyphs or connect to the renderer. The public glyph API's lack of a requested-size parameter remains an explicit integration blocker; protocol coverage is unchanged.


### L983 explicit-size font contract (authored, unverified)

Added an optional public size-aware font-face interface and changed the internal foreignObject painter to request glyphs and kerning in the computed CSS font size. Legacy providers remain compatible but cannot be used for this specific sized text path. The helper/painter remains unreachable from ordinary SVG traversal; protocol coverage is unchanged.


### L983 sized glyph affine raster tests (authored, unverified)

The consolidated painter tests now assert explicit-size glyph mask coverage under non-uniform affine scaling and transactional rejection for legacy-only faces. No test execution or ordinary SVG traversal integration is claimed; protocol coverage is unchanged.


### L983 vertical font metrics contract (authored, unverified)

An optional size-aware vertical metrics contract now describes ascent, descent and line gap in CSS pixels and validates provider output. It is not yet consumed by XHTML line layout, so text baseline behavior and protocol coverage remain unchanged. Tests were authored but not executed in this environment.


### L983 measured line baseline integration (authored, unverified)

The bounded XHTML painter now consumes size-aware vertical font metrics to calculate a common baseline across inline runs and rejects a line box that cannot contain the combined ascent, descent and line gap. Mixed-size and affine-paint tests were added but not executed here. Font fallback vertical metric reconciliation and ordinary SVG traversal integration remain outstanding; SVG protocol coverage is unchanged.


### L983 per-glyph fallback vertical metrics (authored, unverified)

The foreignObject text painter now derives line metrics from the actual font faces selected for glyph placements, including later fallback families. Unused registered fallback faces do not contribute metrics. Grouped tests cover mixed-face metrics and baseline aggregation, but have not been executed. The outer SVG traversal remains disconnected; positive-size foreignObject is still unsupported and SVG protocol coverage is unchanged.


### L983 fallback vertical metrics refinement (authored, unverified)

The painter's line metric aggregation now follows the actual per-glyph fallback face chosen by the bounded glyph lookup; unused family fallback faces do not affect ascent/descent/line-gap aggregation. Tests cover both behaviors and mixed fallback baselines. No shaping or cluster fallback is implied, and protocol coverage remains unchanged.


### L984 SVG foreignObject traversal connection (authored, unverified)

The positive-size foreignObject branch now calls the bounded XHTML tree builder, inherited SVG text metrics, layout, transformed viewport clipping, and staged painter. x/y translation is applied once, the transformed viewport quadrilateral clips output, and subtree opacity is applied at final staging composition. End-to-end Render tests cover translated XHTML background output, viewport clipping, and missing-provider rejection. These tests have not been executed. This does not claim full foreignObject conformance: nested SVG paint delegation and broader CSS/HTML remain outstanding.


### L985 foreignObject compositing integration (authored, unverified)

Added Render-level regressions for foreignObject's SVG clip-path, mask, and group opacity. The tests assert that clip/mask effects apply to the completed XHTML surface and that opacity is applied once at final composition. The normal SVG renderNode wrappers remain responsible for clip-path and mask; the XHTML painter retains its own viewport/overflow clipping. Tests have not been executed. Nested SVG descendants are parsed as a distinct node kind but remain rejected by layout; overall protocol coverage is not re-rated pending verification and broader integration.


### L985 use-reference coverage and L986 nested-SVG guard (authored, unverified)

Added a Render-level test for foreignObject instantiated through `<use>` with x/y placement. Added a guard regression for mixed-content nested SVG: source order and original SVG descendants are retained by the layout tree, but XHTML layout still returns `ErrUnsupportedElement`. Tests have not been executed. Nested SVG rendering is not yet supported; protocol coverage remains unchanged.


### L986 nested SVG viewport planning (authored, unverified)

The XHTML layout tree now emits an ordered nested-SVG paint item for explicit positive fixed width/height viewports, preserving its source subtree and its position between surrounding text runs. Percentage and intrinsic sizing remain unsupported. The paint dispatcher still fails closed with `ErrUnsupportedElement`; nested SVG rendering is not yet counted as supported. Added a focused mixed-content layout regression. Tests are authored but unexecuted.


### Foreign-content / nested SVG integration (L989–L991)

The bounded XHTML `foreignObject` path now delegates retained nested SVG descendants through the ordinary SVG renderer using shared document references and the render-scoped resource budget. Current authored evidence includes nested viewBox/preserveAspectRatio mapping, local and outer-document Gradient references, inherited `currentColor`, cyclic `use` rejection, and transactional rollback. These cases remain **Authored — unverified**: no local Go execution or independent browser comparison is recorded.

L991 is still in progress. Its consolidated regression matrix belongs in `engine_viewport_test.go` and must cover outer clipPath ∩ nested viewport, clipPath plus mask, custom-property inheritance/override/fallback boundaries, empty intersections, alpha-zero masks, and rollback of destination pixels plus temporary/reference state. The XHTML and SVG style scopes must remain distinct. Do not count this integration slice as accepted protocol coverage until focused/full Go tests, vet, and pinned browser-reference comparisons have actually run.


### L991 incremental regression inventory (authored, unverified)

The consolidated `engine_viewport_test.go` now includes public-Render cases for (1) nested SVG viewport clipping intersected with the outer foreignObject clipPath and mask, and (2) CSS custom-property inheritance from the foreignObject host, nested SVG override, missing-variable fallback, and XHTML background isolation. These tests are authored but not executed; no feature is promoted to Executed or Accepted. Remaining L991 items are cyclic/undefined custom-property handling, empty clip and zero-alpha mask controls, and transactional rollback/resource accounting after a nested delegate failure. Independent browser comparison is still required.


L991 has additional authored (not executed) nested-SVG controls in `engine_viewport_test.go`: an outer clipPath with an empty intersection and a fully transparent alpha mask must both suppress all delegated nested SVG output. These complement the clipPath+mask intersection and CSS custom-property scope regressions. Acceptance remains pending actual Go test/vet execution and independent browser comparison.


The existing injected nested-delegate failure regression has been extended to perform a successful render immediately afterward using the same destination, layout plan, and temporary-surface budget. It asserts successful pixel commit and zero remaining temporary-pixel reservations. This recovery case is authored but unexecuted; explicit reference-stack cleanup and CSS custom-property cycle/error coverage remain open L991 items.


L991 adds an authored resolver-level matrix in `engine_viewport_test.go` for CSS custom-property cycles (with and without fallback), undefined variables (with and without fallback), nested fallback through an inherited custom property, and quoted-string preservation. This complements the public Render-level foreignObject inheritance/override/fallback checks. The matrix is **not executed** and does not yet count as accepted protocol coverage; reference-state rollback and edge-touching nested viewport cases remain open.


The L991 regression inventory now also includes an exact edge-aligned nested-SVG viewport case: all four viewport corners are sampled, along with pixels immediately outside each foreignObject edge. It is authored but unexecuted; the protocol coverage status remains unchanged pending Go test/vet execution and independent browser comparison.


L991 now also has an authored regression for a failed `use` instance: after a referenced subtree returns an unsupported-element error, the use/clip reference maps and temporary surface budget must be restored, and the same instance must render successfully when retried with the same state objects. This remains **Authored — unverified** pending test execution and browser comparison.


L991 adds `TestActiveSVGReferenceDepthCombinesReferenceKinds`, covering combined depth accounting across use, clipPath, mask, filter and contextual pattern references, including the max(local-stack-count, active-context-scope-count) behavior. This is an authored helper-level regression only; end-to-end mixed-reference depth-limit and unwind coverage remains open. Not executed; no accepted coverage upgrade.


A second L991 regression, `TestUseReferenceRejectsDepthConsumedByOtherReferenceKinds`, verifies that an active mask scope contributes to the shared limit when a new use reference is entered. At the rejected boundary it checks `ErrDocumentTooComplex`, unchanged destination pixels, unchanged existing reference maps, and no temporary-surface reservation. This is authored but unexecuted; other reference entry points and a full alternating mixed-reference chain remain open.


### L992 incremental regression — clipPath cross-reference depth boundary

Added `TestClipPathReferenceRejectsDepthConsumedByOtherReferenceKinds` beside the existing L991 reference-depth cases in `engine_viewport_test.go`. It fills the clipPath traversal stack to one below the configured limit and seeds an active mask scope, then verifies the clipPath entry is rejected with `ErrDocumentTooComplex` before destination mutation, stack mutation, or temporary-surface reservation.

Status: **Authored — unverified**. This closes only the clipPath entry-point boundary for this particular cross-kind combination. Mask, filter, contextual pattern entry boundaries and a real alternating mixed-reference document with complete unwind assertions remain open. No coverage percentage or acceptance status is upgraded.


### L993 incremental regression — mask and filter shared-depth boundaries

Added two adjacent cases to `engine_viewport_test.go`: `TestMaskReferenceRejectsDepthAtSharedBoundary` drives the mask stack to one below the configured limit before entering another mask, and `TestFilterReferenceRejectsDepthConsumedByOtherReferenceKinds` calls the filter entry point with its active filter stack at the same boundary. Both require `ErrDocumentTooComplex` before destination mutation, stack mutation, or temporary-pixel reservation.

Status: **Authored — unverified**. These cases exercise the mask and filter entry guards independently; they do not yet establish a real alternating reference chain, contextual pattern recursion behavior, or complete cross-kind unwind. No protocol coverage percentage is upgraded.


### L994 incremental regression — contextual Pattern shared-depth rejection

Added `TestContextualPatternRejectsSharedDepthAndPreservesScopes` to `engine_viewport_test.go`. It enters contextual tile construction with `activeReferenceScopes` already one below the document limit, verifies that the build is rejected, and checks the scope counter, definition-building map, cache entries, and failure-generation signal. This specifically exercises the contextual Pattern guard where local use/clip maps may not represent the caller's active traversal.

Status: **Authored — unverified**. This is a direct guard/unwind-state regression, not an end-to-end alternating reference-chain test. No coverage percentage is upgraded.


L994 fixture correction: the mask and filter tests now seed their respective active stacks at the configured limit, and the contextual Pattern test seeds `activeReferenceScopes` at the limit. This matches the production guard's `>= maxSVGReferenceDepth` check, which rejects an additional entry only when the current active depth is already full. These tests remain authored and unverified.


### L995 — Shared reference-depth accounting audit

Reviewed `activeSVGReferenceDepth`: it sums visible use/clipPath/mask/filter/Pattern-definition stacks and uses `activeReferenceScopes` as a lower-bound snapshot when contextual Pattern rendering has replaced local traversal maps. The existing `TestActiveSVGReferenceDepthCombinesReferenceKinds` covers mixed-kind accumulation and the snapshot-vs-visible-map cases. L991–L994 now add direct entry-boundary rejection cases for use, clipPath, mask, filter and contextual Pattern.

The next unresolved acceptance item is an actual parsed SVG document whose nested definitions alternate across those reference kinds. Synthetic stack fixtures are useful boundary tests but are not a substitute for that integration case. All recently added cases remain **Authored — unverified**; no conformance percentage is advanced.


### L995 — Alternating cross-kind integration fixture (2026-12-18)

Added a real `Render`-level fixture in `engine_viewport_test.go` that alternates `use → clipPath → mask → filter → contextual Pattern → use` through parsed SVG definitions. It includes a one-layer positive control and an over-depth chain expected to return `ErrDocumentTooComplex`. This closes the previous gap between synthetic stack fixtures and an actual parsed document, subject to execution.

Status: **Authored — unverified**. The Go test suite has not been run in this environment; the integration fixture and its expected path still require focused execution. This is not a claim of full SVG protocol coverage.

L995 follow-up: the integration test now performs a second below-limit `Render` after the expected depth rejection, checking that one failed render does not poison a subsequent independent render call. This does not replace direct same-budget unwind assertions; those remain a separate acceptance item. Status remains **Authored — unverified**.

### L995/L996 integration follow-up — rendered positive control and same-budget recovery

The below-limit branch of TestAlternatingSVGReferenceChainUsesSharedDepthLimit now checks an interior pixel for opaque red paint. This verifies that the alternating use → clipPath → mask → filter → contextual Pattern → use chain produces visible output, rather than treating a nil render error as sufficient evidence.

L996 adds TestSVGReferenceScopesUnwindAfterNestedFailureAndRetrySameBudget in the same consolidated engine_viewport_test.go group. It injects an error at the deepest nested shared-stack callback and checks error identity, per-kind stack cleanup, zero aggregate active depth, and successful re-entry with the exact same maps and budget. Pattern-specific same-budget retry and nested cache cleanup remain covered in the existing pattern_test.go cases TestContextualPatternReferenceDepthFailureAllowsSameBudgetRetry and TestOuterContextualPatternDoesNotCacheFailedNestedPatternAndCanRetry.

Status: **Authored — unverified**. The execution environment cannot resolve github.com; no Go test, vet, race, or browser comparison is claimed. This incremental reference-safety work does not increase a global coverage percentage.

### L996 follow-up — caller-owned reference scope preservation

Strengthened TestSVGReferenceScopesUnwindAfterNestedFailureAndRetrySameBudget: the initial state now includes a caller-owned use key and a nonzero activeReferenceScopes baseline. The injected nested failure must remove only the four scopes acquired by the nested traversal, preserving the caller key and baseline. The retry uses the same maps and budget and verifies depth accounting includes the preserved caller scope.

Status remains **Authored — unverified**. No global protocol coverage percentage or acceptance upgrade is claimed.

L996 boundary matrix: TestSVGReferenceScopesUnwindAtEveryFailureDepth now exercises injected failures at each nesting depth (1–4), checks preservation of caller-owned scope state and aggregate depth, and verifies same-budget retry. This remains **Authored — unverified**; no protocol coverage percentage is advanced.

L996 Pattern-depth accounting: TestActiveSVGReferenceDepthIncludesPatternBuildScopesWithoutDoubleCounting covers active Pattern definition builds, avoids double-counting when activeReferenceScopes mirrors visible maps, and verifies the shared counter when caller-local maps are not visible. Status remains **Authored — unverified** pending execution.

L996 exact-boundary integration coverage: TestAlternatingSVGReferenceChainRejectsImmediatelyBeyondBoundary drives the actual Render path with increasing use/clipPath/mask/filter/Pattern nesting, requires an adjacent successful/rejected transition, then repeats both cases. Status remains **Authored — unverified** pending Go execution; no global percentage is claimed.


### L997 — SVG 1.1 foreign namespace boundary (planned)

SVG 1.1 §23.1 requires unknown foreign-namespaced elements to be retained for extensibility but ignored for SVG rendering, with unknown foreign attributes likewise ignored. This is distinct from the explicit `foreignObject` exception. Add a renderer namespace gate that prevents both a foreign element and its descendants from painting, while preserving normal SVG siblings and preventing namespaced attributes from colliding with unqualified presentation attributes.

Keep the rendered regression matrix in `engine_viewport_test.go` and parser-level namespace assertions in the existing `xml_test.go`; do not add a new test file. Acceptance requires executed focused/full tests, vet, and a pinned independent-renderer comparison. No coverage percentage is advanced before those checks. L996 cross-kind reference accounting remains authored/unverified and is not declared complete.


### L997 implementation evidence — foreign namespace rendering boundary (authored, unverified)

The renderer now ignores parsed elements whose namespace URI is neither empty (legacy no-namespace SVG) nor the SVG namespace, returning before style, transform, reference, and child traversal. The dedicated `foreignObject` XHTML pipeline is unaffected. `engine_viewport_test.go` adds one Render-level regression covering ignored foreign `ext:rect` plus nested SVG child, non-colliding `ext:fill`, and visible SVG siblings. Evidence remains **Authored — unverified**; execution and independent-renderer comparison are outstanding. This clause is not counted as accepted coverage.


### L996 real-renderer boundary pixel follow-up

`TestAlternatingSVGReferenceChainRejectsImmediatelyBeyondBoundary` now verifies visible opaque-red output from the immediately accepted boundary-adjacent document after the over-limit case is rejected. This supplements adjacent depth transition and retry checks with a positive rendering assertion. Status remains **Authored — unverified** pending Go execution; no coverage percentage is advanced.


### L997 parser identity regression (authored, unverified)

`xml_test.go` now includes a consolidated parser test for expanded foreign element/attribute names, equivalent prefixes bound to the same namespace URI, unqualified-vs-foreign same-local-name isolation, and the standard XLink href exception. The existing `engine_viewport_test.go` Render test checks foreign subtree suppression and ordinary sibling paint. Execution remains outstanding; status stays authored/unverified and no coverage percentage is advanced.


### L997 render-attribute isolation follow-up (authored, unverified)

The consolidated Render regression now checks foreign `transform`, `style`, and `href` attributes in addition to `fill`. It asserts that foreign values neither move nor recolor an SVG shape nor activate `<use>`, while adjacent SVG content still paints. Execution remains outstanding; no coverage percentage or acceptance status is advanced.


### L997 foreignObject attribute boundary (authored, unverified)

A consolidated viewport test now checks that extension-namespaced `style` does not enter the XHTML inline style map, while the ordinary unqualified XHTML `style` still does. The original foreign attribute remains available on the source XML node. Tests have not been executed; no coverage percentage is advanced.


### L997 foreignObject descendant namespace gate (authored, unverified)

A grouped regression now checks two invalid namespace transitions inside XHTML: an arbitrary extension element and an SVG graphics element without an intervening nested `<svg>` viewport. Both must fail with `ErrUnsupportedElement`. The nested SVG delegation path remains separately covered. Tests remain unexecuted and no coverage percentage is advanced.


### L997 nested SVG namespace rendering boundary (authored, unverified)

A nested-SVG integration regression now verifies that the delegated renderer suppresses foreign namespace subtrees and shapes while retaining normal SVG sibling rendering. It complements the outer-document namespace test. Execution remains outstanding; L997 is not accepted and no coverage percentage is advanced.


### L1004 — Nested SVG viewport CSS min/max constraints (2026-12-18)

Nested SVG viewport sizing now applies the SVG geometry min-width, max-width, min-height, and max-height constraints against the containing viewport axis, after resolving declared width/height (including the SVG negative-dimension auto fallback). The behavior reuses the existing geometry constraint resolver, including CSS cascade, custom-property resolution, absolute CSS units, and the max-below-min rule.

Added TestForeignObjectNestedSVGViewportMinMaxConstraints to the existing engine_viewport_test.go, covering percentage constraints and physical-unit constraints with a max value below min. Each rendered result is compared pixel-for-pixel with an explicit nested viewport using the expected constrained used dimensions.

Status: **Authored — unverified**. No local Go execution, vet, race run, or independent browser comparison is claimed. This is incremental SVG 2 geometry-property coverage, not a global SVG conformance percentage.

Next L1005:
1. Add min/max constraint coverage for nested SVG viewports under use-instantiated SVG and symbol references, where the containing viewport basis is inherited from the instance.
2. Verify CSS cascade precedence between stylesheet declarations, inline declarations, and presentation attributes for nested viewport sizing constraints.
3. Keep the cases grouped in engine_viewport_test.go and existing reference tests; change implementation only for a reproducible mismatch.


### L1005 — use/symbol viewport min/max constraints (2026-12-18)

Added TestUseInstanceViewportMinMaxConstraints to the existing engine_viewport_test.go. It exercises both a symbol promoted to an SVG instance viewport and a referenced SVG viewport. In both cases, the use element supplies dimensions below the target root's CSS min-width/min-height; rendering is compared pixel-for-pixel against an explicit nested SVG with the expected constrained used dimensions.

The implementation path is shared with nested SVG rendering: use width/height are copied to the referenced viewport instance, then min/max constraints are resolved by nestedSVGViewportSizeInParent. The earlier L1004 geometry-property applicability change ensures CSS min/max properties apply to nested SVG elements, including cloned use instances.

Status: **Authored — unverified**. Local Go execution and browser differential checks remain outstanding. No SVG protocol coverage percentage is advanced.

Next L1006:
1. Add CSS cascade precedence tests for min/max constraints supplied by presentation attributes, stylesheet rules, and inline style.
2. Cover CSS custom properties and invalid-at-computed-value-time values on use-instantiated viewport roots.
3. Retain the existing consolidated viewport test file; adjust implementation only if a focused test demonstrates a mismatch.


### L1006 — use viewport CSS cascade and computed values (2026-12-18)

Added TestUseInstanceViewportMinMaxCascadeAndVariables in the existing engine_viewport_test.go. Cases cover stylesheet-provided min-width/min-height, inline declarations overriding normal stylesheet declarations, custom-property substitution, and a cyclic custom property invalidating the winning min-width at computed-value time. Each case compares the use-instantiated rendering against an explicit SVG viewport with the expected used dimensions.

Standards clarification: min-width/min-height are CSS sizing properties, not SVG presentation attributes in the SVG presentation-attribute mapping. Consequently, a same-named XML attribute must not be treated as a presentation hint. The test matrix therefore focuses on the valid CSS cascade origins (stylesheet and inline) rather than asserting an unsupported XML presentation-attribute origin.

Status: **Authored — unverified**. No local Go test, vet, race, or browser differential result is claimed. The tests remain consolidated in engine_viewport_test.go.

Next L1007:
1. Add a negative assertion that min-width/min-height XML attributes do not affect nested SVG used dimensions.
2. Cover important declarations and CSS cascade layers for viewport min/max constraints on use instances.
3. Expand width/height and min/max handling only where SVG/CSS specifications require it; retain consolidated tests.


### L1007 — reject non-standard min/max XML presentation attributes (2026-12-18)

Added TestNestedSVGMinMaxXMLAttributesAreNotPresentationHints to engine_viewport_test.go. It verifies that min-width/min-height written as bare XML attributes do not constrain a nested SVG viewport, matching the SVG presentation-attribute mapping; the same document is compared against one without those attributes.

This closes the incorrect presentation-attribute assumption in the earlier L1006 planning note. CSS min/max constraints remain supported through actual stylesheet and style-attribute declarations.

Status: **Authored — unverified**. The test is committed but has not been run locally.

Next L1008:
1. Exercise !important precedence between stylesheet and inline declarations.
2. Exercise cascade-layer ordering for normal and important min/max declarations.
3. Add mixed min/max axis cases, ensuring width and height resolve against their respective containing viewport axes.


### L1008 — important cascade and axis-specific percentages (2026-12-18)

Added TestUseInstanceViewportImportantMinMaxCascade to the existing viewport test file. It covers stylesheet !important over inline normal declarations, inline !important over stylesheet !important declarations in the unlayered author cascade, and percentage min-width/min-height resolution against the containing viewport's independent horizontal and vertical dimensions.

Cascade-layer ordering is deliberately not asserted in this increment: the current test evidence does not establish complete @layer parsing and ordering behavior for this CSS subset. It remains a follow-up rather than encoding speculative expectations.

Status: **Authored — unverified**. No local Go test, vet, race, or browser differential run is claimed.

Next L1009:
1. Inspect and test the implemented @layer parser/order semantics before adding layer precedence expectations.
2. Add max-width/max-height percentage tests alongside min constraints, including max-below-min normalization.
3. Cover stylesheet source order and selector specificity for use-instantiated viewport roots.


### L1009 — cascade-layer ordering for use viewport constraints (2026-12-18)

Inspected collectCSSRules and stylesheetPropertyExcludingLayers: the renderer parses named @layer blocks and layer-order registration, with normal declaration order and reversed important layer rank. Added TestUseInstanceViewportCascadeLayerOrdering to exercise both directions using pixel comparisons against explicit viewports: later named layer wins normal declarations, while earlier named layer wins important declarations.

Status: **Authored — unverified**. These focused tests are committed but have not been executed locally.

Next L1010:
1. Cover selector specificity and source-order tie breaking for stylesheet min/max declarations on referenced SVG roots.
2. Add max-width/max-height percentage and max-below-min tests on use instances.
3. Inspect any failing behavior before changing the cascade implementation.


### L1010 — selector cascade and max-size constraints (2026-12-18)

Added TestUseInstanceViewportSpecificitySourceOrderAndMaxConstraints to engine_viewport_test.go. The cases cover ID-plus-type selector specificity over a later lower-specificity rule, later source order for equal specificity, independent percentage max-width/max-height resolution, and CSS normalization when max is smaller than min (the effective maximum is raised to the minimum).

Implementation inspection confirmed svgGeometrySizeConstraintValues resolves each axis against its own containing viewport dimension and normalizes max < min before svgConstrainGeometrySize applies the used size.

Status: **Authored — unverified**. No local Go test or browser differential result is claimed.

Next L1011:
1. Add selector-list specificity regression cases, including the maximum specificity behavior implemented by this selector parser.
2. Cover CSS-wide keywords (inherit, initial, unset, revert, revert-layer) on viewport min/max constraints.
3. Inspect and test nested named-layer ordering and repeated layer declarations before changing implementation.


### L1011 — CSS-wide keywords on viewport constraints (2026-12-18)

Added TestUseInstanceViewportCSSWideConstraintKeywords to the consolidated viewport test file. It verifies that initial and unset remove a non-inherited min-width constraint, and that revert-layer in a later named layer exposes the declaration from the earlier layer. Pixel comparisons use explicit nested SVG viewports as the expected result.

Status: **Authored — unverified**. No local Go test or browser differential result is claimed.

Next L1012:
1. Add selector-list and functional-pseudo specificity cases supported by the CSS selector parser.
2. Cover CSS-wide inherit/revert behavior only after verifying the relevant computed-value and origin semantics in this renderer.
3. Add nested/repeated @layer registration cases and ensure ordering remains stable across multiple style elements.


### L1012 — selector-list specificity and nested layer ordering (2026-12-18)

Added two focused tests in engine_viewport_test.go. Selector/layer cases cover selector-list specificity, :is() maximum argument specificity, nested sublayer ordering, and repeated layer declarations across separate style elements without changing the first registered order. CSS-wide keyword cases cover inherit from the immediate defs parent element and revert to the renderer's modeled lower-origin state (no author-origin constraint).

Status: **Authored — unverified**. These cases are specification-directed regression coverage; no local Go test or browser differential run is claimed.

Next L1013:
1. Verify the new selector-list and functional-pseudo tests against actual selector matching, then fix any implementation discrepancy exposed.
2. Expand viewport constraints to calc()/min()/max()/clamp() and invalid-at-computed-value cases.
3. Exercise cascade rollback across nested layers and inline declarations, including revert-layer on an unlayered stylesheet rule.


### L1013 — CSS math and computed-value rollback (2026-12-18)

Added TestUseInstanceViewportCSSMathAndInvalidComputedConstraint for calc(), min(), max(), clamp(), and a missing custom-property reference that becomes invalid at computed-value time. Added TestUseInstanceViewportUnlayeredRevertLayer to verify that reverting an unlayered author declaration exposes the named author layer beneath it.

The cases compare rendered pixels against explicit SVG viewport dimensions. The missing-variable case expects the invalid min-width declaration to behave as unset rather than retaining a partial constraint.

Status: **Authored — unverified**. No local Go test or browser differential result is claimed.

Next L1014:
1. Expand CSS math tests to mixed units, percentages, nested functions, and arithmetic edge cases.
2. Verify custom-property fallback, cyclic variables, and invalid substitution for min/max viewport constraints.
3. Inspect computed-value inheritance and cascade rollback for min/max-height as well as width.


### L1014 — mixed CSS math, variables, and height-axis constraints (2026-12-18)

Added TestUseInstanceViewportMixedMathAndCustomPropertyFallback and TestUseInstanceViewportHeightAxisMathAndPercentageConstraints. Coverage includes percentage-plus-pixel calc(), nested min()/max(), var() fallback, cyclic custom properties becoming invalid at computed-value time, and min-height/max-height percentage and calc() resolution against the vertical containing viewport.

Implementation inspection confirms svgCSSMathLength resolves percentage terms using the supplied axis reference and svgGeometrySizeConstraintValues resolves width and height independently. Custom-property substitution is exercised through the existing resolveCSSVariables path.

Status: **Authored — unverified**. No local Go test or browser differential result is claimed.

Next L1015:
1. Verify variable fallback and cycle behavior for min/max declarations across inherited custom properties and nested use instances.
2. Cover negative math results, zero, and non-finite/invalid math expressions.
3. Test percentage constraints on nested SVG viewports with a non-root containing viewport and non-square dimensions.


### L1015 — inherited variables, math range, and nested viewport percentages (2026-12-18)

Added TestUseInstanceViewportInheritedCustomPropertyAndCycleFallback for inherited custom properties, cyclic-variable fallback, division-by-zero invalid math, and negative sizing math clamped to the non-negative range. Added TestUseInstanceViewportNestedContainingViewportPercentages to exercise min-width/min-height percentages inside a non-root, non-square nested SVG viewport.

These are render-comparison regression cases based on the current axis-specific viewport reference and custom-property resolver. In particular, the negative max-width case expects the CSS math result to clamp to zero before the non-negative sizing constraint is applied.

Status: **Authored — unverified**. No local Go test or browser differential result is claimed.

Next L1016:
1. Verify nested viewport percentages with viewBox scaling, preserveAspectRatio variants, and omitted dimensions.
2. Exercise inherited custom properties through multiple ancestor levels and shadowed declarations.
3. Expand invalid CSS math tokenization, including malformed functions, incompatible dimensions, and comments around operators.


### L1050 — SVG 2 image sizing cascade and min/max interoperability (2026-12-18)

Audited image width/height and min/max sizing against SVG 2 Geometry Properties §7.8 and CSS 2.1 §10.4. The existing geometry-property resolver already applies presentation-hint/XML-attribute fallback ordering, stylesheet/inline cascade, custom-property substitution, and CSS-wide keyword handling. The replaced-element constraint resolver already treats min/max as non-inherited by default, honors explicit inherit, and rejects invalid/negative values at computed-value resolution.

Added grouped coverage to image_element_test.go:
- stylesheet width/height override XML presentation attributes and min/max constraints affect both analytical bounds and rendered pixels;
- inline declarations override stylesheet rules, custom properties inherit through an ancestor, and inherit / initial / unset resolve on min/max constraints;
- invalid-at-computed-value geometry declarations do not fall back to lower-priority XML attributes;
- negative and unresolved min/max declarations are ignored, while a valid var() fallback remains effective, for both ratio and no-ratio replaced images.

No production change was justified by this audit. Tests are authored but unverified; do not count them as executed or reference-compared.

Next L1051:
1. Add a nested transformed-viewport Render fixture combining CSS image sizing constraints with viewBox scaling and preserveAspectRatio.
2. Audit image sizing for SVG 2 intrinsic sizing inputs when root width/height are percentages, auto, or CSS-wide keywords, keeping intrinsic ratio separate from default object size.
3. Check invalid/negative width and height math at computed-value time against SVG 2 and CSS sizing rules; keep geometry bounds and raster paint in parity.


### L1051 — nested transformed viewport image sizing (2026-12-18)

Added TestImageNestedTransformedViewportMinMaxRasterParity to the existing image_element_test.go. The table covers nested SVG viewports with a non-zero viewBox origin, non-uniform viewport mapping, a translated/rotated/skewed ancestor, and nested preserveAspectRatio meet, slice, and none. For each mode, the auto-sized image constrained by min-width/max-height is compared pixel-for-pixel with an equivalent explicit 5×5 image; analytical local bounds are also asserted.

Status: Authored — unverified. The test has not run locally and has no independent browser/WPT comparison. Next: extend the same fixture to mixed-axis min/max constraints and image overflow clipping, then audit intrinsic metadata when embedded SVG root dimensions are percentage/auto/CSS-wide values.


### L1051 — embedded SVG intrinsic sizing metadata matrix (2026-12-18)

Added two consolidated regressions to image_element_test.go:
- TestEmbeddedSVGIntrinsicSizingCSSAndPercentageMetadataMatrix checks absolute presentation dimensions, absolute CSS overrides, one absolute axis plus viewBox ratio, percentage dimensions, auto dimensions, initial/unset, and absolute dimensions supplied through custom properties.
- TestEmbeddedSVGImagePercentageRootDimensionsUseViewBoxRatioNotPercentages verifies end-to-end geometry and raster output: root percentages do not become intrinsic dimensions, while viewBox supplies the 4:1 ratio and the auto-sized image uses the 300×75 default object size.

The matrix distinguishes intrinsic dimensions from intrinsic ratio and default object size. Tests are authored but unverified; no runtime or independent browser result is claimed.


L1051 follow-up: added TestEmbeddedSVGIntrinsicSizingStylesheetAndInvalidVariables in image_element_test.go. It covers stylesheet absolute dimensions overriding XML attributes, stylesheet percentage dimensions remaining non-intrinsic, and invalid winning var() declarations not reviving lower-priority XML dimensions. Existing TestEmbeddedSVGRootOverflowAndReferencingImageClipMatrix (L812) already exercises the independent overflow decisions at the referenced SVG root and the outer image positioning rectangle; L1051 will reuse and extend that grouped matrix only where a missing interaction is found.


L1051 syntax follow-up: the newly appended Go raw-string fixtures were normalized to literal Go backtick delimiters in commit 538bf7400008e6b60c3f760381cd320b03b3da6d. The source was re-fetched and confirmed to contain no escaped-backtick sequences. This is a source inspection only, not a gofmt or compilation result.


### L1051 — extreme finite intrinsic-ratio arithmetic (2026-12-18)

Audited the embedded SVG sizing helper for finite ratios whose derived missing dimension is nevertheless unrepresentable. A finite ratio can still produce +Inf or underflow to zero when multiplied/divided by a finite intrinsic axis. Updated svgEmbeddedIntrinsicSizing to validate the derived axis before returning a two-axis intrinsic size; when it cannot be represented as a positive finite float, it preserves the known intrinsic axis and falls back to the corresponding default-object dimension for the missing axis.

Added TestEmbeddedSVGIntrinsicSizingExtremeFiniteRatioDoesNotOverflow to image_element_test.go. It covers both overflow directions, both underflow directions, and representable extreme results. The change is authored but unverified; no Go execution, formatting, vet, or browser comparison is claimed.


## 2026-12-18 — embedded SVG intrinsic sizing follow-up (L1052)

Added a grouped regression in `image_element_test.go` separating embedded SVG intrinsic metadata from root viewport min/max constraints. The matrix covers stylesheet min/max constraints on absolute intrinsic dimensions, custom-property min/max constraints when only a viewBox ratio exists, and percentage root dimensions combined with min/max declarations.

This is source-level regression coverage only. It has not been executed and does not advance the protocol coverage assessment. Raster image support remains **Partial**; local Go execution and independent renderer comparison are still required.
## 2026-12-18 — embedded SVG CSS-wide sizing values (L1053)

Extended the existing `TestEmbeddedSVGIntrinsicSizingStylesheetAndInvalidVariables` matrix in `image_element_test.go` with four cases: `initial`/`unset`, inline and stylesheet `revert`, and negative CSS dimensions. The cases distinguish CSS-wide initial sizing from presentation-attribute fallback and verify that invalid negative dimensions do not become intrinsic sizes.

This is authored source coverage only. Tests have not been executed; it does not establish conformance or change the SVG protocol coverage percentage. Embedded raster image support remains **Partial**.
## 2026-12-18 — root SVG intrinsic dimension scaling safety (L1054)

Updated root SVG intrinsic dimension derivation to avoid intermediate float64 overflow/underflow when scaling a single absolute dimension by the viewBox ratio. The new helper uses mantissa/exponent scaling and falls back only when the final derived dimension is not positive and finite.

Added `TestRootSVGIntrinsicDimensionScalingIsFiniteAndStable` in `svg2image_test.go`, covering large and tiny representable results plus unrepresentable derived dimensions. This is source-level coverage only; tests have not been executed and no protocol coverage percentage is claimed.
## 2026-12-18 — embedded SVG extreme aspect-ratio handling (L1055)

Updated embedded SVG intrinsic aspect-ratio calculation to use exponent-scaled arithmetic. This preserves representable subnormal ratios and rejects overflowed/infinite or underflowed/zero ratios. An invalid absolute-dimension ratio may fall back to a valid viewBox ratio.

Added `TestEmbeddedSVGIntrinsicAspectRatioExtremeViewBoxExtents` in the existing `image_element_test.go`, covering subnormal, overflow, underflow, and valid-viewBox fallback cases. Source-level coverage only; tests have not been executed and protocol coverage status is unchanged.
## 2026-12-18 — embedded SVG raster ratio scaling safety (L1056)

Hardened expanded embedded-SVG raster aspect-ratio calculation with a new exponent-scaled multi-factor helper, avoiding intermediate overflow/underflow when the final ratio is representable. Embedded SVG intrinsic missing-axis calculations now use the shared safe dimension helper as well.

Added `TestRootSVGScaledProductRatioExtremeIntermediates` to `svg2image_test.go`, covering finite results despite extreme intermediate factors and rejection of unrepresentable final results. Source-level coverage only; tests have not been executed.
## 2026-12-18 — embedded SVG viewport pixel mapping bounds (L1057)

Hardened embedded SVG expanded-viewBox viewport mapping: coordinates are validated, safely normalized, clamped to raster edges, and rounded only after bounds enforcement. Invalid mapping releases its reserved temporary pixel budget and returns an error.

Added `TestEmbeddedSVGViewBoxPixelCoordinateBoundsAndExtremes` in `image_element_test.go`, covering edge clamping, extreme finite extents, subnormal offsets, and invalid inputs. Status: authored but not executed.
## 2026-12-18 — empty embedded SVG viewport semantics (L1058)

Corrected `svgImageIntrinsicBounds`: an empty embedded SVG intrinsic viewport is now preserved instead of falling back to the entire allocated raster. This prevents overflow-painted pixels from becoming the intrinsic viewport. Extended `TestEmbeddedSVGRasterSeparatesIntrinsicViewportFromPaintedBounds` with an empty-viewport regression. The feImage path is separate and was not changed.


## 2026-12-18 — feImage embedded SVG render-failure cleanup (L1059)

Added `TestDecodeFilterImageDataURIReleasesEmbeddedSVGRasterBudgetAfterRenderFailure` to the existing `filter_test.go`. A positive-size unsupported `foreignObject` forces the embedded SVG document to fail during nested rendering after raster allocation. The regression checks that no image or release callback escapes and that temporary pixel usage, embedded SVG source-byte usage, and embedded-reference depth all return to zero.

This is authored source-level coverage only. The test has not been executed; it does not establish feImage acceptance or change the protocol coverage assessment. Positive-size `foreignObject` remains unsupported.


## 2026-12-18 — empty-region embedded SVG feImage validation (L1060)

Added `TestSVGFilterEmptyRegionValidatesEmbeddedSVGAndReleasesBudget` to the existing `filter_test.go`. The test uses a valid intrinsic-size SVG data URI with a zero-sized filter region and verifies that validation succeeds while temporary pixels, embedded SVG source bytes, and embedded-reference depth return to zero. This complements the existing corrupt raster feImage payload test for empty regions.

Authored source-level coverage only; the test has not been executed. It does not change the protocol coverage percentage or imply independent renderer conformance.

## 2026-12-18 — malformed embedded SVG cleanup (L1061)

Added `TestDecodeFilterImageDataURIMalformedEmbeddedSVGReleasesBudget` to the existing grouped `filter_test.go`. It passes malformed SVG markup through the feImage data-URI decoder and asserts no image/release callback escapes and all three accounting dimensions (temporary pixels, embedded SVG bytes, nested depth) return to baseline.

Authored source-level coverage only. The test has not been executed; protocol coverage percentage and independent renderer conformance are unchanged.

## 2026-12-18 — zero-width feImage primitive region (L1062)

Updated `filter.go` so an embedded SVG feImage whose computed primitive region is empty is not rasterized a second time after the existing strict preflight. The preflight remains responsible for validating the complete SVG payload, including malformed documents. A transparent primitive surface is still produced so downstream filter result semantics remain intact. Added `TestSVGFilterZeroWidthFeImagePrimitiveSkipsRasterizationAfterValidation` with valid and malformed embedded SVG cases and resource-accounting assertions.

The test is authored but not executed. This is a targeted execution-path optimization, not a claim of complete feImage or SVG protocol coverage; coverage percentages and independent renderer conformance remain unchanged.

## 2026-12-18 — zero-height feImage primitive region (L1063)

Expanded `TestSVGFilterEmptyFeImagePrimitiveSkipsRasterizationAfterValidation` in the existing `filter_test.go` to include zero-height cases in addition to zero-width cases. Both valid and malformed embedded SVG payloads are exercised for each geometry, with assertions that temporary pixels, embedded SVG bytes, and nesting depth return to zero. The strict preflight continues to reject malformed SVG even when no primitive pixels can be painted.

The test remains authored but unexecuted. No protocol coverage percentage or renderer-conformance claim is changed.

## 2026-12-18 — full raster payload decoding for empty filters (L1064)

The `applySVGFilter` fast path for an empty overall filter region now fully decodes raster `feImage` data URIs, rather than relying solely on `image.DecodeConfig`-style header inspection. The decoded image is immediately released, returning temporary pixel accounting to its prior value. Existing corrupt-PNG coverage now asserts pixel, embedded-byte, and nesting-depth counters are restored; a valid-PNG regression confirms valid raster data remains accepted.

Tests are authored but not executed. This closes a validation-path gap; it does not change the measured SVG protocol coverage percentage or establish independent renderer conformance.


## 2026-12-18 — empty same-document feImage primitive regions (L1065)

The same-document fragment execution path now skips subtree rasterization when the computed feImage primitive region is empty, while still allocating a transparent result surface. Preflight continues to enforce fragment syntax, target existence, reference cycles, and combined reference-depth limits. Added grouped coverage in filter_test.go for a valid empty-region fragment, transparent output, pixel-budget cleanup, and rejection of a cyclic fragment.

The tests are authored but unexecuted. This is a targeted empty-region execution optimization; it does not change the measured protocol coverage percentage or establish independent renderer conformance.


## 2026-12-18 — transformed/clipped empty feImage subregions (L1066)

Added grouped helper-level coverage in `filter_test.go` proving that a positive-area primitive subregion becomes empty after a translation moves it outside the device viewport, and that a primitive subregion outside the filter region is hard-clipped to empty. This exercises the transformed geometry intersection used by `feImage` before allocation and reference rasterization. Tests are authored but unexecuted; no global coverage percentage or renderer-conformance claim changes.


## 2026-12-18 — JPEG/GIF empty-filter feImage payload validation (L1067)

Added grouped tests in `filter_test.go` for valid and truncated JPEG and GIF data URIs when the overall filter region is empty. The valid cases verify strict decode acceptance and release of temporary pixel reservations; truncated cases verify decode rejection and restoration of all relevant budget counters. Tests are authored but unexecuted. No overall SVG protocol coverage percentage or independent-renderer conformance claim changes.


## 2026-12-18 — nested feImage depth guard for empty terminal regions (L1068)

Added `TestSVGFilterFeImageReferenceDepthIsBoundedForEmptyPrimitiveRegion`. An over-depth same-document feImage chain ends in a zero-area primitive; validation must still return `ErrDocumentTooComplex`. This confirms empty raster output does not weaken structural reference-cycle/depth validation. Test authored but unexecuted; no global SVG coverage percentage change.


## 2026-12-18 — exact feImage reference-depth boundary (L1069)

Added `TestSVGFilterFeImageReferenceDepthAcceptsExactLimitForEmptyPrimitiveRegion` to the existing `filter_test.go`. The fixture builds a same-document feImage reference chain that reaches exactly `maxSVGReferenceDepth`; its final feImage has a zero-area primitive region. Validation must accept the inclusive boundary, complementing L1068's over-limit rejection case.

Evidence: authored — unverified. Local Go execution, formatting, vet, and independent renderer comparison remain outstanding. No global SVG protocol coverage percentage or feImage acceptance claim changes.


## 2026-12-18 — nested SVG state restoration after render errors (L1070)

Added `TestRenderTreeWithBudgetRestoresNestedViewportAndCachesAfterError` to the existing `temporary_surface_budget_test.go`. A nested SVG installs a distinct viewBox viewport and then encounters a descendant non-finite transform. The regression checks restoration of the caller's viewport, background context, pattern-cache scope and failure generation, plus preservation of pre-existing embedded-byte accounting and release of temporary pixel/reference accounting.

Evidence: authored — unverified. This is a resource/state-unwind regression; it does not change the measured SVG protocol coverage percentage or establish independent renderer conformance.


## 2026-12-18 — embedded SVG decode budget failure unwind (L1071)

Added `TestDecodeEmbeddedSVGImageUnwindsBudgetOnByteAndDepthFailures` to the existing `image_element_test.go`. Both cases enter through `decodeEmbeddedSVGImage`, the data-URI decode path used by image elements: one exhausts the cumulative source-byte budget before decode; the other reaches the nesting-depth guard after a successful temporary byte reservation. Assertions verify that byte reservations unwind and that pixel/reference accounting remains unchanged. Nested image traversal remains intentionally disabled by secure static mode; this test covers the reachable entry guard, not recursive nested-image rendering.

Evidence: authored — unverified. No global SVG protocol coverage percentage or independent-renderer conformance claim changes.


## 2026-12-18 — feImage URI fragment decoding and rejection (L1072)

Added `TestSVGFilterFeImageFragmentURIDecodingAndRejection` to the existing `filter_test.go`. Through the filter validation/render entry point, it checks percent-encoded ASCII and UTF-8 IDs, literal plus preservation (URI path decoding rather than form/query decoding), encoded slash and percent characters, malformed escapes, invalid/overlong UTF-8, empty fragments, and absolute/relative external document references. The accepted cases must resolve to the decoded XML ID; invalid or unsupported references must be rejected. This does not add external-resource fetching or claim complete URI-reference normalization.

Evidence: authored — unverified. No global SVG protocol coverage percentage or independent-renderer conformance claim changes.


## 2026-12-18 — feImage data URI metadata and payload boundaries (L1073)

Added `TestValidateFilterImageDataURIHeaderAndPayloadBoundaries` to the existing `filter_test.go`. It exercises the actual feImage data-URI validator with case-insensitive MIME/base64 metadata and MIME parameters, percent-encoded binary payloads, malformed percent escapes, non-canonical Base64 pad bits, forbidden line breaks, MIME/payload mismatches, unsupported media types, and malformed MIME parameters. Existing `filterImageHref` tests already cover SVG2 `href` precedence over `xlink:href`, including explicitly empty and whitespace-only modern attributes; no duplicate precedence test was added.

Evidence: authored — unverified. No global SVG protocol coverage percentage or independent-renderer conformance claim changes.


## 2026-12-18 — feImage empty data and MIME parameter ordering (L1074)

Added `TestValidateFilterImageDataURIEmptyPayloadAndParameterOrdering` to the existing `filter_test.go`. It verifies that multiple MIME parameters may appear in different orders before the terminal case-insensitive `;base64` marker, while empty PNG/SVG payloads and a `;base64` marker placed before a later MIME parameter are rejected. Validation goes through the production `validateFilterImageDataURI` path.

Evidence: authored — unverified. No global SVG protocol coverage percentage or independent-renderer conformance claim changes.


## 2026-12-18 — feImage MIME parameter grammar (L1075)

Added `TestValidateFilterImageDataURIMIMEParameterGrammar` to the existing `filter_test.go`. The grouped cases cover a quoted MIME parameter containing a semicolon, duplicate parameter names (including case-insensitive duplicates), a parameter without a value, and an empty parameter name. The tests exercise the production feImage validator and keep all data-URI contract tests together.

Evidence: authored — unverified. No Go execution, formatting, vet, or independent-renderer comparison is claimed. No global SVG protocol coverage percentage is inferred.


## 2026-12-18 — feImage reserved payload characters (L1076)

Added `TestValidateFilterImageDataURIPreservesPayloadReservedCharacters` to the existing `filter_test.go`. It asserts the shared header parser preserves the payload boundary and raw payload bytes, then validates an embedded SVG data URI containing a literal plus and a percent-encoded comma. This specifically guards against accidental form/query decoding (where plus becomes a space) and against splitting the payload at commas after the first separator.

Status: authored — unverified. No Go execution, formatting, vet, or independent-renderer comparison is claimed.


## 2026-12-18 — feImage raster percent-decoding semantics (L1077)

Added `TestInspectFilterImageDataURIPercentDecodesRasterPayloadExactlyOnce` to the existing `filter_test.go`. The test constructs a valid PNG whose bytes are percent-encoded, then appends a literal plus, `%2C`, and `%252C`. It checks the decoded byte suffix directly: plus remains plus, `%2C` becomes comma, and `%252C` becomes the literal bytes `%2C` after exactly one decoding pass.

Status: authored — unverified. No Go execution, formatting, vet, or independent-renderer comparison is claimed.


## 2026-12-18 — feImage raster decoded-byte ceiling (L1078)

Added `TestInspectFilterImageDataURIEnforcesExactDecodedByteLimit` to the existing `filter_test.go`. The fixture builds a valid PNG with a correctly checksummed `tEXt` chunk inserted before `IEND`, allowing the complete PNG byte stream to be exactly the 8 MiB raster payload ceiling or one byte larger. Both Base64 and percent-encoded data URI paths are exercised: the exact limit must be accepted and the one-byte-over payload rejected.

Status: authored — unverified. The test has not been run locally; formatting, compilation, and runtime behavior remain to be checked.


## Embedded SVG Data URI resource boundary update (2026-12-18)

The embedded SVG source-byte ceiling is now explicitly tested at the inclusive boundary for Base64 and percent-encoded payloads. Base64 accounting subtracts terminal padding from the decoder's maximum decoded length before reserving source bytes. Exact-limit acceptance and one-byte-over rejection are source-level regressions in `image_element_test.go`; runtime verification remains pending. This does not change the separate raster pixel ceiling or claim complete SVG image conformance.


Embedded SVG Base64 padding follow-up (2026-12-18): malformed short payloads whose terminal padding would make the decoder's maximum-length estimate negative are rejected before byte reservation. Grouped regressions assert that malformed payloads do not leak source-byte or raster-pixel budget. Runtime execution remains pending.


Embedded SVG parse/render cleanup update (2026-12-18): the existing `image_element_test.go` now contains a table-driven regression for malformed XML and render-node failure after embedded-document setup. It checks source-byte, raster-pixel, nesting-depth, and reference-stack restoration against pre-existing enclosing-document reservations. Runtime verification is pending.


The malformed Base64 padding regression now also includes non-empty prefixes (`A=`, `A==`, and `AA===`) to exercise padding arithmetic independently of empty payloads. Runtime verification remains pending.


Embedded SVG sibling aggregate budget update (2026-12-18): `image_element_test.go` now covers simultaneous sibling raster reservations, independent/idempotent releases, successful reuse after release, and real decode-path rejection for aggregate source-byte and pixel-budget overflow. Runtime verification remains pending.


## Embedded image data-URI matrix update (L1082, 2026-12-18)

The existing `image_element_test.go` now contains a table-driven PNG/JPEG/GIF × Base64/percent-encoding decode matrix, plus malformed percent-escape and MIME/decoded-format mismatch rejection cases. These tests also assert that temporary pixel/source-byte reservations are not changed on preflight rejection and that successful raster decodes release their pixel reservation.

Assessment remains **source-level / unverified** until focused and full Go tests execute. Independent renderer comparison remains outstanding for visual image sizing/sampling behavior. This is not a global SVG coverage percentage and does not close the broader SVG image requirement.


## RFC 2397 metadata parameter update (L1083, 2026-12-18)

The existing image test group now covers case-insensitive image media types and terminal Base64 markers, MIME parameters before the marker, quoted parameter values, parameterized percent-encoded payloads, and invalid/non-terminal Base64 marker placements and the ordinary base64=1 MIME parameter form. Valid cases are checked through both the header parser and full raster decoding. Status: **source-level / unverified** pending Go test execution.


## Raster decoder failure cleanup update (L1084, 2026-12-18)

Added a truncated PNG data-URI test where DecodeConfig succeeds but full image decoding fails. It asserts that the post-header pixel reservation is released and caller-owned pre-existing pixel/source-byte counters remain unchanged. Status: **source-level / unverified**.


## JPEG/GIF decoder failure cleanup parity (L1085, 2026-12-18)

Added JPEG and GIF truncated-payload regressions. Each requires a readable image header but a failing full decode, and asserts that failed data-URI decoding does not leak pixel reservations or modify existing caller budget counters. Status: **source-level / unverified**.


## Data URI payload size and Base64 padding update (L1086, 2026-12-18)

Added percent-decoded size checks at exactly maxEmbeddedSVGResourceBytes and one byte above, strict Base64 canonical-padding/remainder/alphabet tests, and public-path rejection checks that preserve existing resource counters. Exact-limit arbitrary payload is expected to pass the size gate but may subsequently fail image parsing. Status: **source-level / unverified**.


## Exact Base64 decoded-size accounting (L1087, 2026-12-18)

Raster data URIs and embedded SVG documents now share an allocation-free Base64 syntax/decoded-size validator. It accounts for one/two padding bytes and rejects malformed Base64 shape before decoding, with exact resource-limit comparison. Tests cover canonical and malformed encodings, exact decoded-size limit classification, and percent-encoded NUL/non-ASCII suffix handling. Status: **source-level / unverified**.


## 2026-12-18 — embedded raster exact decoded-byte limit (L1088)

Added `TestDecodeEmbeddedRasterAcceptsValidPNGAtExactDecodedByteLimit` to the existing `image_element_test.go`. Unlike the previous size-classification test, this builds a structurally valid PNG with a CRC-correct `tEXt` chunk whose complete decoded byte stream is exactly `maxEmbeddedSVGResourceBytes`, then exercises the full embedded raster decode path. It checks the decoded dimensions and that releasing the successful raster reservation restores both temporary pixel and embedded-source-byte counters.

Status: **Authored — unverified**. The large-boundary test has not been executed; no Go test, formatting, vet, or independent-renderer result is claimed. This closes only the exact-limit valid-PNG test gap, not general SVG image conformance.


## 2026-12-18 — valid embedded raster exact-limit encoding parity (L1089)

Extended the L1088 regression in the existing `image_element_test.go` so the same valid CRC-correct PNG, whose complete decoded bytes equal `maxEmbeddedSVGResourceBytes`, is decoded through both canonical Base64 and RFC 2397 percent-encoded payloads. Both production-path cases assert the 1×1 result and release temporary pixel/source-byte reservations.

Status: **Authored — unverified**. The percent-encoded exact-limit case expands the input substantially and has not been executed. No runtime or global protocol-coverage claim is made.


## 2026-12-18 — image meet letterboxing with overflow visible (L1090)

Added `TestDrawSVGImageMeetOverflowVisibleKeepsLetterboxTransparent` to the existing `image_element_test.go`. A 2:1 raster is placed in a square image viewport with `preserveAspectRatio="xMidYMid meet"` and `overflow="visible"`. The regression checks that the centered source pixels render while both letterbox bands and pixels outside the positioning viewport remain transparent. This complements the existing slice-overflow visibility matrix and distinguishes content overflow from the unused meet area.

Status: **Authored — unverified**. No Go execution or renderer comparison is claimed.


## 2026-12-18 — image none scaling with visible overflow (L1091)

Added `TestDrawSVGImageNoneOverflowVisibleFillsOnlyPositioningViewport` to `image_element_test.go`. A 2:1 raster is non-uniformly scaled into a square image viewport with `preserveAspectRatio="none"` and `overflow="visible"`. Every pixel inside the positioning rectangle must contain the source color, while the entire surrounding canvas remains transparent. Together with L1090 and the existing slice tests, this separates meet letterboxing, none stretching, and slice overflow.

Status: **Authored — unverified**. No Go execution or independent renderer comparison is claimed.


## 2026-12-18 — transformed image meet letterboxing (L1092)

Added `TestDrawSVGImageMeetLetterboxFollowsTranslatedNonUniformTransform` to the existing `image_element_test.go`. A two-color 2:1 raster is placed in a square local viewport with `xMidYMid meet`, then the image element receives a translation followed by non-uniform scaling. Pixel assertions verify that the letterbox and source-color halves follow the transformed local geometry and that pixels outside the transformed painted content remain transparent.

Status: **Authored — unverified**. Transform-list composition and exact raster sample expectations still require Go execution; no runtime pass or independent renderer parity is claimed.


## 2026-12-18 — rotated image viewport inverse-mapping bounds (L1093)

Added `TestDrawSVGImageMeetRotatedViewportDoesNotPaintBoundingBoxCorners` to `image_element_test.go`. The test rotates a square image positioning viewport containing a 2:1 raster rendered with `xMidYMid meet`. It checks source-color samples after rotation and verifies that corners of the rotated viewport's axis-aligned bounding box remain transparent, guarding against filling the bounding box instead of inverse-mapping the actual transformed geometry.

Status: **Authored — unverified**. Rotation composition and sample coordinates have not been validated by executing Go tests.


## 2026-12-18 — rotated image and ancestor clipPath intersection (L1094)

Added `TestDrawSVGImageRotatedViewportIntersectsAncestorClipPath` to the existing `image_element_test.go` group. It applies a user-space rectangular clip to a group containing a rotated, `meet`-scaled raster image. Pixel checks cover the visible intersection, image content outside the ancestor clip, and clip area outside the transformed image.

Status: **Authored — unverified**. The transformed sample coordinates and clipPath compositing behavior require Go test execution.


## 2026-12-18 — nested ancestor clipPaths on transformed image (L1095)

Added `TestDrawSVGImageTranslatedScaledNestedAncestorClipPaths` to `image_element_test.go`. Two nested user-space clipPaths constrain a translated and non-uniformly scaled raster image. The test checks pixels in the intersection and transparent pixels outside the inner clip, outside the image, and outside the outer clip.

Status: **Authored — unverified**. Pixel coordinates and nested clip composition have not been validated by executing Go tests.


## 2026-12-18 — direct image clipPath and ancestor parity (L1096)

Added `TestDrawSVGImageDirectClipPathMatchesAncestorClipPath` to the existing `image_element_test.go`. A translated and non-uniformly scaled raster image receives a user-space clipPath directly on the image element. The direct clip geometry is expressed in image-local coordinates; the equivalent ancestor-group clip is expressed in parent coordinates after the image transform. The test compares complete output, then checks intersection and exterior pixels. This covers the distinction between element-local transforms and user-space clipping at the image integration boundary.

Status: **Authored — unverified**. The new test has not been run locally, and no independent renderer comparison is claimed.



## 2026-12-18 — image objectBoundingBox clipPath under transform (L1097)

Added `TestDrawSVGImageObjectBoundingBoxClipPathMatchesParentSpaceClip` to the existing `image_element_test.go`. A fractional `objectBoundingBox` clip is applied directly to a non-square raster image with translation and non-uniform scaling. The fixture compares its output with an equivalent `userSpaceOnUse` clip on an ancestor group, expressed in parent coordinates after the image transform. Pixel assertions check the clipped interior and all sampled exterior edges.

Status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.



## 2026-12-18 — fractional image object bounds under nested transforms (L1098)

Added `TestDrawSVGImageFractionalObjectBoundsClipPathWithNestedTransforms` to the existing `image_element_test.go`. The image has a non-zero origin and fractional width/height, is nested beneath translation and non-uniform scaling, and receives an `objectBoundingBox` clip. Its complete raster is compared with an equivalent `userSpaceOnUse` clip expressed in parent coordinates. Pixel checks cover interior and exterior edges, guarding against normalization from rounded device bounds or applying the CTM more than once.

Status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.



## 2026-12-18 — image objectBoundingBox clip inside nested SVG viewport (L1099)

Added `TestDrawSVGImageObjectBoundingBoxClipInNestedSVGRestoresOuterViewport` to the existing `image_element_test.go`. The fixture places an image with an `objectBoundingBox` clip inside a nested SVG viewport with a non-zero viewBox origin and non-zero x/y. Pixel checks cover the transformed clip interior and exterior. A percentage-sized sibling after the nested SVG verifies that the outer viewport basis is restored rather than accidentally retaining the nested viewBox dimensions.

Status: **Authored — unverified**. The test has not been executed locally; no browser-renderer comparison or conformance claim is made.



## 2026-12-18 — image clip unit parity across nested SVG viewport modes (L1100)

Added `TestDrawSVGImageClipUnitsMatchInsideNestedSVGPreserveAspectRatioModes` to the existing `image_element_test.go`. A table-driven matrix covers nested SVG `preserveAspectRatio` values `xMidYMid meet`, `xMidYMid slice`, and `none`. For each mode, the complete raster output from an image-level `objectBoundingBox` clip is compared byte-for-byte with the equivalent image-level `userSpaceOnUse` clip expressed in the image's local user coordinate system. The test also verifies that the result contains both painted image content and transparent clipped exterior.

Status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.



## 2026-12-18 — nested image clip and ancestor clip intersection (L1101)

Added `TestDrawSVGImageNestedObjectClipIntersectsAncestorClipAcrossViewportModes` to the existing `image_element_test.go`. For nested SVG `meet`, `slice`, and `none` viewport mappings, the image's objectBoundingBox clip is intersected with an ancestor userSpaceOnUse clip. Each complete raster is compared with the equivalent image-local userSpaceOnUse clip under the same ancestor clip. Pixel assertions cover a visible intersection, regions excluded by the ancestor boundary, and a following sibling that must remain unaffected after the nested clip scope exits.

Status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.



## 2026-12-18 — image clip versus nested SVG viewport overflow (L1102)

Added `TestDrawSVGImageClipIntersectsNestedViewportOverflowAcrossModes` to the existing `image_element_test.go`. The matrix covers nested SVG `meet`, `slice`, and `none` mappings with explicit `overflow:hidden` and `overflow:visible`. Each case compares complete raster output for equivalent image-level objectBoundingBox and userSpaceOnUse clips. Pixel checks distinguish image content outside the nested SVG viewport (discarded for hidden, retained for visible), verify content inside the viewport, and ensure a following outer sibling is not affected by the nested viewport compositing scope.

Status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.



## 2026-12-18 — visible nested image overflow with ancestor clipPath (L1103)

Added `TestDrawSVGImageVisibleNestedOverflowIntersectsAncestorClip` to the existing `image_element_test.go`. The matrix covers nested SVG `meet`, `slice`, and `none` with `overflow:visible`, while an ancestor userSpaceOnUse clip intersects the image's objectBoundingBox clip. Complete raster output is compared with an equivalent image-local userSpaceOnUse clip. Pixel checks confirm that image paint outside the nested viewport is retained only where the ancestor clip permits it, excluded regions remain transparent, and a following sibling is unaffected.

Status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.



## 2026-12-18 — nested image viewport failure cleanup and retry (L1104)

Added `TestDrawSVGImageNestedViewportFailureReleasesSurfaceAndAllowsRetry` to the existing `image_element_test.go`. The test builds a nested SVG with viewport overflow clipping and an image whose malformed embedded PNG forces a deterministic decode failure after the nested viewport staging surface is allocated. It verifies that the destination raster is unchanged, temporary pixel accounting returns to zero, and the shared caller viewport dimensions/origin are restored. It then replaces the malformed data with a valid embedded PNG and retries with the same budget, verifying the image and a following sibling are rendered and all temporary reservations are released.

Status: **Authored — unverified**. The Go test has not been executed locally; no passing result is claimed.



## 2026-12-18 — nested image transform failure recovery (L1105)

Added `TestDrawSVGImageNestedTransformFailureRestoresClipStackAndAllowsRetry` to `image_element_test.go`. The scenario renders an embedded image inside an overflow-clipped nested SVG, itself under a user-space clipPath. The image uses a finite but extremely large transform, causing its transformed paint bounds to overflow only after the embedded PNG has decoded successfully. This places the failure inside image painting after both staging surfaces and the clip-reference scope have been established. Assertions cover unchanged destination pixels, zero outstanding temporary pixel reservations, restoration of the caller-owned viewport dimensions/origin, and an empty clip-reference stack. The transform is then corrected and the same node graph, stack, and budget are reused; the test checks the embedded image, a following sibling, and complete reservation cleanup.

Status: **Authored — unverified**. No local Go test execution or independent renderer comparison is claimed.



## 2026-12-18 — nested image temporary pixel-budget exhaustion and retry (L1106)

Added `TestDrawSVGImageNestedViewportAndAncestorClipBudgetFailuresRecover` to the existing `image_element_test.go`. Two independent cases deliberately exhaust the shared temporary pixel budget at different allocation boundaries. The first leaves room for the ancestor clipped target layer but not the nested SVG viewport staging surface. The second uses a visible-overflow nested SVG and leaves exactly enough headroom for the ancestor layer plus the embedded 2×2 PNG decode, forcing the later ancestor clip-mask allocation to fail. Each case asserts `ErrTemporaryPixelLimit`, unchanged destination pixels, preservation of the pre-existing caller reservation (rather than incorrectly resetting it to zero), restoration of viewport dimensions/origin, and an empty clip-reference stack. The test then releases the caller's reservation and retries with the same node graph and budget object, checking image and sibling pixels plus zero outstanding reservations.

Status: **Authored — unverified**. No local Go test execution or independent renderer comparison is claimed.



## 2026-12-18 — nested image decode at the aggregate temporary pixel boundary (L1107)

Added `TestDrawSVGImageNestedViewportDecodeExactTemporaryPixelBoundary` to `image_element_test.go`. The nested SVG's 8×6 viewport staging surface reserves 48 pixels, and its embedded 2×2 PNG decode reserves another four. The exact-boundary case begins with precisely 52 pixels of remaining budget and must render successfully. The one-pixel-over case begins with 51 pixels of headroom and must return `ErrTemporaryPixelLimit` from image decoding. Assertions verify unchanged destination pixels on failure, preservation of pre-existing caller reservations, restoration of viewport dimensions/origin, empty clip stack, and successful retry after releasing the caller reservation.

Status: **Authored — unverified**. No local Go test execution or independent renderer comparison is claimed.



## 2026-12-18 — fractional nested viewport budget with non-origin raster bounds (L1108)

Added `TestDrawSVGImageFractionalNestedViewportBudgetWithNonOriginBounds` to `image_element_test.go`. The destination raster has non-origin bounds `(-3,5)-(5,11)`, so its allocated size is 8×6 = 48 pixels. The nested SVG viewport uses fractional dimensions 4.5×3.25 and a fractional origin (0.25, 0.5). The test confirms that temporary-surface accounting follows the allocated raster size (48 pixels), not the fractional user-space viewport area. With four additional decoded PNG pixels, 52 pixels of headroom succeeds exactly while 51 returns `ErrTemporaryPixelLimit`. It checks unchanged destination pixels on failure, preservation of caller reservations, viewport restoration, empty clip stack, successful retry, and an interior image pixel.

Status: **Authored — unverified**. No local Go test execution or independent renderer comparison is claimed.

## 2026-12-18 — percentage image geometry in fractional nested viewport (L1109)

Added `TestDrawSVGImagePercentagesUseFractionalNestedViewport` to `image_element_test.go`. The fixture uses a fractional nested SVG viewport and viewBox, then positions and sizes an embedded raster image with percentage x/y/width/height. Interior and exterior pixel checks distinguish the nested user-space percentage basis from the outer viewport basis.

Status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.

## 2026-12-18 — percentage image geometry across nested viewBox meet/slice (L1110)

Added table-driven `TestDrawSVGImagePercentagesFollowNestedViewBoxMeetSliceMapping` to `image_element_test.go`. It verifies that percentage image geometry is resolved in the nested viewBox coordinate system before the viewBox is mapped with centered meet or slice alignment into a fractional viewport. Pixel checks cover the expected image region and excluded regions.

Status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.

## 2026-12-18 — transformed fractional nested viewport, clipping, and sibling isolation (L1111)

Added `TestDrawSVGImagePercentagesUnderTransformedNestedViewportKeepSiblingIsolation` to `image_element_test.go`. It combines a translated/non-uniformly scaled ancestor, fractional nested viewport, centered meet mapping, and percentage-sized embedded image. Assertions cover image pixels, transparent exterior/clip regions, and a later sibling rectangle to detect leaked nested clipping state.

Status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.

## 2026-12-18 — transformed nested viewport and ancestor clipPath intersection (L1112)

Added `TestDrawSVGImageTransformedNestedViewportIntersectsAncestorClipPath` to `image_element_test.go`. It intersects a translated nested SVG viewport's own overflow clip with a user-space ancestor clipPath. Percentage-sized image geometry fills the nested viewBox. Assertions cover the intersection, each non-overlap side, and a later sibling.

Status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.

## 2026-12-18 — fractional ancestor clip edges under non-uniform transform (L1113)

Added `TestDrawSVGImageNonUniformTransformFractionalAncestorClipEdges` to `image_element_test.go`. It combines non-uniform ancestor scaling, a fractional user-space clipPath, nested SVG overflow clipping, and a full-viewBox embedded image. Assertions sample the transformed intersection interior and exterior edges, plus a following sibling.

Status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.

## 2026-12-18 — fractional translation and clip coverage under non-uniform scale (L1114)

Added `TestDrawSVGImageFractionalTranslationAndScalePreserveClipCoverage` to `image_element_test.go`. It combines fractional ancestor translation, non-uniform scaling, a fractional user-space clipPath, nested SVG overflow clipping, and an embedded image. Pixel checks target fully included/excluded pixel centers and a later sibling.

Status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.

## 2026-12-18 — partial coverage at transformed fractional clip edges (L1115)

Added `TestDrawSVGImageFractionalTransformedClipEdgesRetainPartialCoverage` to `image_element_test.go`. It samples partial-alpha pixels at transformed fractional clip boundaries, fully excluded pixels, and a later sibling after a nested SVG image is clipped.

Status: **Authored — unverified**. The expected partial alpha values have not been checked by local Go execution or an independent renderer.

## 2026-12-18 — fractional ancestor clip intersecting nested viewport overflow (L1116)

Added `TestDrawSVGImageFractionalClipIntersectionWithNestedViewport` to `image_element_test.go`. It intersects a transformed fractional user-space clipPath with nested SVG overflow clipping around an embedded image. Pixel assertions cover the intersection interior, partial-alpha boundary pixels, excluded regions, and following sibling isolation.

Status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.


## 2026-12-18 — nested image viewBox meet/slice under transformed ancestor clipping (L1117)

Added `TestDrawSVGImageNestedViewBoxMeetSliceRespectAncestorClip` to `image_element_test.go`. Table-driven meet/slice fixtures exercise a nested image viewport under a translated, non-uniformly scaled ancestor clip. Pixel checks distinguish meet letterboxing from slice coverage and verify the clipped exterior and following sibling.

Status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.


## 2026-12-18 — non-zero nested viewBox origin with preserveAspectRatio none under ancestor clipping (L1118)

Added `TestDrawSVGImageNonZeroViewBoxOriginNonePreservesAncestorClip` to `image_element_test.go`. The test uses a non-zero viewBox origin, anisotropic `preserveAspectRatio="none"` mapping, and a transformed ancestor clip around a nested SVG image. Pixel assertions cover the interior, excluded regions, and following sibling isolation.

Status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.


## 2026-12-18 — non-zero viewBox origin with meet/slice alignment (L1119)

Added `TestDrawSVGImageNonZeroViewBoxOriginMeetSliceRespectAncestorClip` to `image_element_test.go`. The table-driven cases exercise `xMidYMid meet` and `xMidYMid slice` over viewBox `10 20 2 4`, under the same transformed ancestor clip. Samples distinguish meet's letterboxed area from slice's cropped content, and check excluded regions and following sibling isolation.

Status: **Authored — unverified**. Focused/full Go tests, formatting, vet, and independent renderer comparison have not been run.


## 2026-12-18 — fractional non-zero viewBox origin and viewport clipping (L1120)

Added `TestDrawSVGImageFractionalNonZeroViewBoxMeetSliceClipEdges` to `image_element_test.go`. The `xMidYMid meet` and `slice` cases use fractional nested viewport placement/dimensions, a fractional non-zero viewBox origin, and a translated/scaled ancestor user-space clip. Assertions require partial-alpha edge coverage, opaque red image content, transparent excluded pixels, and following sibling isolation.

Status: **Authored — unverified**. No Go test, formatting, vet, or independent renderer run is claimed.


## 2026-12-18 — fractional preserveAspectRatio alignment matrix (L1121)

Added `TestDrawSVGImageFractionalViewBoxAlignmentMeetSliceClip` to the existing image test group. Six table-driven cases combine `xMinYMin`, `xMidYMid`, and `xMaxYMax` with both `meet` and `slice`, using fractional non-zero viewBox coordinates, fractional nested viewport geometry, and a transformed ancestor clip. Assertions check fractional clip-edge coverage, opaque image content, excluded transparency, and sibling isolation.

Status: **Authored — unverified**. No Go test, gofmt, vet, or independent renderer run is claimed.


## 2026-12-18 — colored raster evidence for meet/slice alignment offsets (L1122)

Added `embeddedAlignmentPatternPNG` and `TestDrawSVGImageColoredBandsExposeViewBoxAlignmentOffsets` to the existing image test group. Unlike the preceding solid-color fixture, the generated 8×8 embedded PNG contains spatially varying colors. Six cases cover `xMinYMin`, `xMidYMid`, and `xMaxYMax` with both `meet` and `slice`; each checks for multiple opaque image colors and compares the sampled viewport color signature to ensure alignment choices are observably distinct.

Status: **Authored — unverified**. No local Go test, gofmt, vet, or independent renderer run is claimed.


## 2026-12-18 — stable raster-band alignment assertions (L1123)

Added `embeddedVerticalBandsPNG` and `TestDrawSVGImageVerticalBandsIdentifyMeetSliceAlignment` in the existing image test group. The fixture consists of three broad solid vertical RGB bands. The `meet` geometry uses a center sample that remains inside the letterboxed image for all three x alignments; the `slice` geometry uses a portrait viewport to force horizontal source cropping and samples interior columns. Both modes require opaque samples and distinct color sequences for `xMinYMin`, `xMidYMid`, and `xMaxYMax`.

Status: **Authored — unverified**. No local Go test, gofmt, vet, or independent renderer run is claimed.


## 2026-12-18 — RGB band classification and vertical alignment matrix (L1124)

Added `classifyAlignmentBand`, `embeddedHorizontalBandsPNG`, and `TestDrawSVGImageHorizontalBandsIdentifyVerticalAlignment` to the existing image test group. RGB samples are classified using interpolation-tolerant thresholds into red/green/blue bands; transparent and unclassified samples fail. The test isolates vertical alignment with `xMidYMin`, `xMidYMid`, and `xMidYMax`, covering both `meet` (vertical letterboxing) and `slice` (vertical source cropping), and samples only the shared visible interior.

Status: **Authored — unverified**. No local Go test, gofmt, vet, or independent renderer run is claimed.


## 2026-12-18 — exact raster-band expectations and nine-keyword matrix (L1125)

Added `equalBandSequence` and strengthened `TestDrawSVGImageHorizontalBandsIdentifyVerticalAlignment`. Instead of merely requiring three sampled sequences to differ, the test now checks explicit red/green/blue band classifications for the selected stable sample rows in both `meet` and `slice`. It exercises all nine combinations of `xMin`, `xMid`, `xMax` with `YMin`, `YMid`, and `YMax`; expected sequences are selected by the Y component, making the vertical-alignment expectation invariant across horizontal keywords.

Status: **Authored — unverified**. No local Go test, gofmt, vet, or independent renderer run is claimed.


## 2026-12-18 — X-axis expected RGB sequences and full keyword cross-product (L1126)

Strengthened `TestDrawSVGImageVerticalBandsIdentifyMeetSliceAlignment` with the shared tolerant `classifyAlignmentBand` helper and explicit expected color-band sequences for both `meet` and `slice`. The test now exercises all nine alignment keyword combinations and indexes expected sequences by the X component, asserting that all three Y variants preserve the same horizontal raster signature. The `meet` sample points are inside the common overlap of the three image placements; `slice` samples are inside the common visible crop region.

Status: **Authored — unverified**. No local Go test, gofmt, vet, or independent renderer run is claimed.


## 2026-12-18 — two-dimensional raster-grid alignment identity (L1127)

Added a unique-color 3×3 embedded raster fixture and a table-driven test to the existing `image_element_test.go` group. Both `meet` and `slice` exercise all nine alignment keywords. Horizontal and vertical geometry variants sample multiple stable interior points, assert expected grid-cell coordinates, and verify the orthogonal coordinate is invariant. Status: **Authored — unverified**. No local Go execution, formatting, vet, or independent renderer comparison is claimed.




## 2026-12-18 — transformed ancestor clipping of the two-dimensional grid (L1128)

Added `TestDrawSVGImageAlignmentGridUnderTransformedAncestorClip` in `image_element_test.go`. The test reuses the nine-cell raster, nests it in an SVG viewport, and applies a translated/non-uniformly scaled ancestor with a `userSpaceOnUse` clipPath. It checks multiple visible cell identities, transparent pixels outside the effective clip intersection, and an unaffected following sibling. Status: **Authored — unverified**. No local Go test, gofmt, vet, or independent renderer run is claimed. Next: L1129 will exercise object-bounding-box clipping and fractional geometry against equivalent parent-space clipping.

## 2026-12-18 — objectBoundingBox and userSpaceOnUse ancestor clip equivalence (L1129)

Added `TestDrawSVGImageAlignmentGridObjectBoundingBoxClipMatchesUserSpace` in `image_element_test.go`. A fractional `objectBoundingBox` clip on a translated/non-uniformly scaled ancestor is compared pixel-for-pixel with its equivalent `userSpaceOnUse` rectangle. The test also checks grid-cell identity, transparent exterior samples, and following-sibling isolation. Status: **Authored — unverified**. No local Go test, gofmt, vet, or independent renderer run is claimed. Next: L1134 reverses the ellipse clip coordinate-unit order.


## 2026-12-18 — objectBoundingBox clipping across nested transforms (L1130)

Added `TestDrawSVGImageAlignmentGridObjectBoundingBoxClipWithNestedTransforms` to `image_element_test.go`. It compares a fractional object-bounding-box clip on a doubly transformed ancestor with the equivalent `userSpaceOnUse` rectangle, requiring full-raster equality and checking central grid identity, transparent exterior pixels, and sibling isolation. Status: **Authored — unverified**. No local Go test, gofmt, vet, or independent renderer run is claimed. Next: L1131 will verify the intersection of nested ancestor clipPaths under transformed raster content.


## 2026-12-18 — nested ancestor clip intersection (L1131)

Added `TestDrawSVGImageAlignmentGridNestedClipIntersectionMatchesSingleClip` to `image_element_test.go`. An outer `userSpaceOnUse` clip and inner fractional `objectBoundingBox` clip are applied to the transformed nested SVG image. The full raster is compared with a single clip for the expected intersection; grid identity, transparent exterior pixels, and sibling isolation are also checked. Status: **Authored — unverified**. No local Go test, gofmt, vet, or independent renderer run is claimed. Next: L1132 reverses the clip coordinate-system order and checks the same effective intersection.


## 2026-12-18 — reversed nested clip coordinate-system order (L1132)

Added `TestDrawSVGImageAlignmentGridNestedObjectBoundingBoxOuterClipIntersectionMatchesSingleClip` to `image_element_test.go`. An outer fractional `objectBoundingBox` clip and inner `userSpaceOnUse` clip are applied to transformed nested raster content and compared with a single equivalent intersection clip. Grid identity, transparent exterior pixels, and sibling isolation are checked. Status: **Authored — unverified**. No local Go test, gofmt, vet, or independent renderer run is claimed. Next: L1133 introduces non-rectangular clip geometry into nested intersection coverage.


## 2026-12-18 — nested non-rectangular ellipse clip intersection (L1133)

Added `TestDrawSVGImageAlignmentGridNestedEllipseClipIntersectionMatchesSingleClip` to `image_element_test.go`. A `userSpaceOnUse` outer ellipse and fractional `objectBoundingBox` inner ellipse clip transformed nested raster content. The full raster is compared with an equivalent single ellipse clip, with center-cell identity, exterior transparency, and following-sibling isolation assertions. Status: **Authored — unverified**. No local Go test, gofmt, vet, or independent renderer run is claimed. Next: L1134 reverses the ellipse clip coordinate-unit order.


## 2026-12-18 — clip-child rotation pivot regression (L1147)

Added `TestDrawSVGImageAlignmentGridClipChildRotationPivotMatrixEquivalence` to the existing `image_element_test.go` group. The test covers fractional non-origin pivots in wide and tall non-square object bounding boxes, plus equivalent user-space clip geometry. SVG pivot rotation is compared pixel-for-pixel with its expanded affine matrix.

Evidence status: **Authored — unverified**. This is source-level regression inventory only; no local test, formatting, vet, or independent renderer result is claimed.


## 2026-12-18 — composed clip-child pivot transforms (L1148)

Added `TestDrawSVGImageAlignmentGridClipChildPivotTransformComposition` to the existing `image_element_test.go` group. It combines fractional-pivot rotation, translation, and non-uniform scale, compares the transform list with its combined affine matrix, and checks nested-ancestor behavior plus following-sibling isolation.

Evidence status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.


## 2026-12-18 — pivot clip coordinate-unit parity under ancestor clipping (L1149)

Added `TestDrawSVGImageAlignmentGridPivotClipUnitsMatchUnderAncestorClip` to the existing `image_element_test.go` group. Wide and tall non-square targets compare a fractional-pivot objectBoundingBox clip with explicitly rotated userSpaceOnUse geometry. Both render beneath a translated, scaled, and rotated ancestor with its own user-space clip; a sibling assertion checks local clip isolation.

Evidence status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.


## 2026-12-18 — reversed nested clip coordinate-unit order (L1150)

Added `TestDrawSVGImageAlignmentGridObjectAncestorClipIntersectsUserSpaceLocalClip` to the existing `image_element_test.go` group. Wide and tall non-origin targets combine an objectBoundingBox ancestor clip with a userSpaceOnUse local clip. The full raster is compared against an equivalent mapped user-space ancestor clip under a transformed group; a sibling outside the group checks scope isolation.

Evidence status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.


## 2026-12-18 — non-rectangular ancestor clip with transformed local clip (L1151)

Added `TestDrawSVGImageAlignmentGridEllipseAncestorClipWithTransformedLocalClip` to the existing `image_element_test.go` group. Fractional wide/tall targets compare a rotated elliptical objectBoundingBox ancestor clip with its affine-mapped userSpaceOnUse equivalent, intersected with a translated/scaled local user-space clip. Assertions cover full-raster parity, partial-alpha edge coverage, and following-sibling isolation.

Evidence status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.


## 2026-12-18 — independently transformed nested non-rectangular clips (L1152)

Added `TestDrawSVGImageAlignmentGridNestedTransformedNonRectangularClips` to the existing `image_element_test.go` group. Fractional wide/tall targets combine a transformed objectBoundingBox ellipse ancestor clip and a separately transformed userSpaceOnUse path clip beneath a transformed group. Each clip transform list is compared with its explicit affine matrix. Assertions cover complete raster parity, partial-alpha edges, and following-sibling isolation.

Evidence status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.


## 2026-12-18 — reversed nested clip coordinate units (L1153)

Added `TestDrawSVGImageAlignmentGridUserAncestorObjectLocalClip` to `image_element_test.go`. Fractional wide/tall targets combine a transformed userSpaceOnUse ancestor clip with an independently transformed objectBoundingBox local path clip. The local transform is mapped through the target bounding-box affine transform and compared against equivalent user-space geometry. Partial-alpha edge coverage and following-sibling isolation are included.

Evidence status: **Authored — unverified**. Local Go execution and independent renderer comparison remain outstanding.


## 2026-12-18 — objectBoundingBox clips on non-rectangular element bounds (L1154)

Added `TestDrawSVGImageAlignmentGridObjectClipUsesNonRectangularElementBounds` to the existing `image_element_test.go` group. A non-rectangular closed path defines the clipped element's exact geometric bounds. Its independently transformed objectBoundingBox clip is compared against an equivalent userSpaceOnUse clip mapped through those bounds, beneath a separately transformed user-space ancestor clip. Partial-alpha edge coverage and following-sibling isolation are asserted.

Evidence status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.


## 2026-12-18 — Bézier geometric extrema in objectBoundingBox mapping (L1155)

Added `TestDrawSVGImageAlignmentGridObjectClipUsesBezierGeometricBounds` to `image_element_test.go`. The clipped path combines a cubic arch and quadratic return whose control-point hull extends beyond the true curve bounds. The transformed objectBoundingBox clip is compared with analytically mapped userSpaceOnUse geometry beneath an independently transformed ancestor clip. Partial-alpha edge coverage and following-sibling isolation are asserted.

Evidence status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.


## L1163–L1164 — extreme finite ClipPath geometry spans (2026-12-18)

Added two consolidated render regressions to `clip_test.go`:

- `TestClipPathObjectBoundingBoxRejectsUnrepresentableGeometrySpan`: finite endpoints with an unrepresentable difference must fail closed with `ErrUnsupportedTransform` while constructing the `objectBoundingBox` clip transform.
- `TestClipPathObjectBoundingBoxPreservesLargeRepresentableGeometrySpan`: a representable span around a very large coordinate origin remains usable when a large-origin root `viewBox` maps it into a small raster viewport; the test checks both retained and clipped pixels.

Normative context: SVG 1.1 Second Edition §14.3 (`clipPath` / `clipPathUnits`) and Chapter 7 coordinate-system / `viewBox` mapping rules. The implementation-specific overflow error is a safety boundary, not a normative SVG-mandated error value.

Status: **Authored — unverified**. Tests have not been executed in this workflow. No independent renderer comparison or complete clipping-conformance claim is made. Remaining boundaries include transformed/stroked bounds, nested referenced geometry, and integer-coordinate edge behavior.


## L1165 — ClipPath normative mapping and robustness boundary (2026-12-18)

Reconciled the L1163–L1164 regressions against SVG 1.1 Second Edition §14.3.2 (`clipPathUnits`) and §7.7 (`viewBox`). The former anchors objectBoundingBox clip coordinate interpretation; the latter anchors mapping the large-origin user-space fixture into the output viewport.

Important separation: SVG defines coordinate and clipping semantics, but does not require IEEE-754 float64 or a specific `ErrUnsupportedTransform` result. Overflow rejection, finite-matrix checks, integer-coordinate safety, and bounded temporary allocation are implementation robustness obligations. They are not added to the SVG normative denominator.

Status remains **Authored — unverified**. Open coverage includes zero/degenerate object bounds, transformed and stroked geometry spans, nested referenced resources, all relevant `preserveAspectRatio` mappings, and integer-coordinate conversion limits. No independent renderer comparison is claimed.


## L1166 — clipPath degenerate object bounds (2026-12-18)

Added a consolidated `clip_test.go` regression for zero-width and zero-height line/rectangle targets using `clipPathUnits="objectBoundingBox"`. The test checks fail-closed output, absence of a render error caused by non-finite transforms, and isolation of a following sibling. This records an implementation robustness policy for degenerate reference boxes; it does not convert undefined normative behavior into a universal SVG conformance claim.

Status: **Authored — unverified**. Focused/full Go tests, go vet, and independent renderer comparison remain outstanding. Next L1167: transformed and stroked target bounds at extreme but representable magnitudes, separating geometric reference bounds from stroke extents and device-coordinate conversion.



## L1167 — transformed stroked objectBoundingBox target (2026-12-18)

Added `TestClipPathObjectBoundingBoxStrokeDoesNotExpandReferenceBounds` to the existing `clip_test.go`. The render fixture combines a non-zero-origin rectangle, a thick stroke, nested translation and non-uniform scale, and a half-width objectBoundingBox clip. It checks that stroke-only paint outside the geometric left bound does not expand the clip reference box, that the clipped interior remains visible, that the geometric right half stays excluded, and that a following sibling remains independent.

Status: **Authored — unverified**. Sample positions, runtime output, and independent renderer parity remain outstanding. This test targets the distinction between geometric object bounds and stroke-painted bounds; it does not claim coverage of every geometry family or vector-effect behavior.



## L1168 — nested group and use objectBoundingBox targets (2026-12-18)

Added `TestClipPathObjectBoundingBoxNestedGroupAndUseBounds` to `clip_test.go`. The test covers a translated group whose reference box spans multiple children, a referenced rectangle painted through a positioned `use` instance, half-width objectBoundingBox clips, and an independent document sibling. It checks visible interiors, excluded exterior pixels, and sibling isolation.

Status: **Authored — unverified**. No local test execution or renderer parity is claimed. Temporary-surface budget exhaustion/release behavior remains the next targeted area.



## L1169 — temporary clip surface budget lifecycle (2026-12-18)

Added `TestClipTemporarySurfaceBudgetReservationLifecycle` to `clip_test.go`. It verifies successful reservations, idempotent release, allocation bounds with a non-zero rectangle origin, release after allocation, over-budget rejection, and negative reservation rejection. The test targets implementation resource accounting shared by clip masks and other intermediate surfaces; it is not an SVG 1.1 conformance clause.

Status: **Authored — unverified**. Full render traversal failure injection and local test execution remain outstanding.



## L1170 — extreme translated device-coordinate inversion (2026-12-18)

Added `TestClipAffineInverseExtremeTranslatedDeviceCoordinates` to `clip_test.go`. It exercises inverse mapping for finite affine transforms with large positive/negative origins, including rotation with anisotropic scaling and shear. Expected local coordinates are checked using a tolerance appropriate to float64 spacing at those magnitudes.

Status: **Authored — unverified**. This is a numeric robustness test of the clip compositing inverse transform, not a claim of SVG 1.1 conformance or large-raster support. No local execution is claimed.



## L1171 — nested clip allocation failure cleanup (2026-12-18)

Added `TestNestedClipTemporarySurfaceBudgetFailureRestoresState` to `clip_test.go`. With a one-pixel destination and only two temporary pixels remaining, the outer and nested clip layers consume the remaining budget; the nested mask allocation then fails. The test checks `ErrTemporaryPixelLimit`, restoration to the pre-existing budget baseline, unwound clip reference markers, and a successful retry after clearing synthetic pressure.

Status: **Authored — unverified**. The test has not been executed locally; it is a targeted regression assertion, not a measured pass.



## L1172 — extreme user coordinates in a bounded viewport (2026-12-18)

Added `TestClipExtremeViewBoxCoordinatesStayWithinViewportSurface` to `clip_test.go`. It parses and renders a complete SVG document with a large positive viewBox origin (`1e150)) and finite extents into an 8×4 destination. Pixel assertions cover the included and excluded halves of the clipped target plus an unclipped sibling. It also checks that the temporary-surface budget returns to zero.

Status: **Authored — unverified**. The fixture has not been executed locally; no pass or renderer-parity claim is made.



## L1173 — nested clip cycle termination and sibling reuse (2026-12-18)

Added `TestNestedClipReferenceCycleDoesNotLeakIntoSiblingReuse` to `clip_test.go`. An outer → inner → outer reference cycle is expected to fail closed without painting. The test verifies temporary-surface and clip-stack cleanup, then repairs the inner definition and reuses the same outer clip on the same target to confirm later traversal is not poisoned.

Source audit: `renderNode` checks active clip references and the combined use/clip reference depth before descending; clip markers and temporary layers are released with deferred cleanup.

Status: **Authored — unverified**. The regression test has not been executed; exact maximum-depth boundary coverage remains open.



## L1174 — negative extreme origins and mixed-sign transforms (2026-12-18)

Added `TestClipNegativeExtremeViewBoxWithMixedSignTransforms` to `clip_test.go`. It renders a large negative viewBox origin into an 8×4 destination with a positive target translation and negative clipPath translation, checking the intersection, excluded pixels, sibling rendering, and temporary-surface release.

Status: **Authored — unverified**. The test has not been executed.

## L1175 — exact combined use/clip reference-depth boundary (2026-12-18)

Added `TestClipCombinedReferenceDepthExactBoundary` to `clip_test.go`. It seeds 128 active use scopes and 127 clip scopes, verifies that one further clip reference is accepted at the configured maximum, then verifies that an additional scope rejects the next reference with `ErrDocumentTooComplex` without changing the active baseline or retaining temporary pixels.

Status: **Authored — unverified**. This directly exercises the combined depth guard with pre-seeded active stacks; actual nested `use` expansion remains a follow-up.



## L1176 — actual nested use expansion plus descendant clip depth (2026-12-18)

Added `TestNestedUseExpansionReachesCombinedClipReferenceBoundary` to `clip_test.go`. It generates a real chain of nested `<use>` elements ending in a clipped rectangle. The max−1 use chain must allow the terminal clip reference at the combined maximum; the max use chain must reject the clip reference with `ErrDocumentTooComplex`. Both paths assert temporary-surface accounting returns to zero, and the accepted path asserts visible output.

Status: **Authored — unverified**. The test has not been executed locally.



## L1177 — mixed-sign affine shear pixel intersection (2026-12-18)

Added `TestClipMixedSignShearTransformPixelIntersection` to `clip_test.go`. It applies a mixed-sign affine shear/translation matrix to a clipped rectangle, then checks a known interior pixel, an excluded pixel, an unclipped sibling, and temporary-surface cleanup on an 8×8 output.

Status: **Authored — unverified**. The test has not been executed.

## L1178 — reuse of clipped definitions across independent use instances (2026-12-18)

Added `TestUseInstancesReuseClippedDefinitionWithoutCrossContamination` to `clip_test.go`. Two `<use>` instances share one clipped definition at distinct x offsets. The test checks each clipped interior, transparent exterior pixels, and temporary-surface cleanup.

Status: **Authored — unverified**. The test has not been executed; nested-use instance chains remain follow-up coverage.



## L1179 — nested use inside independently clipped instance groups (2026-12-18)

Added `TestNestedUseInsideClippedInstancesKeepsIndependentTransforms` to `clip_test.go`. Two referenced groups each contain a nested use of one shared shape and apply a clip path; separate outer use instances are placed at distinct offsets. The test checks clipped interior pixels, transparent exterior pixels, and temporary-surface cleanup.

Status: **Authored — unverified**. The test has not been executed.

## L1180 — rotated clip geometry and fractional translation (2026-12-18)

Added `TestRotatedClipWithFractionalTranslationPixelEdges` to `clip_test.go`. A 45-degree clipPath transform with fractional translation is checked on an 8×8 viewport using interior, exterior, and sibling pixels, plus temporary-surface accounting.

Status: **Authored — unverified**. The test has not been executed.



## L1181 — distinct affine transforms including reflection (2026-12-18)

Added `TestNestedClippedUseInstancesWithDistinctAffineTransforms` to `clip_test.go`. Two nested-use groups share a shape while using independent clip paths; one group is translated and the other translated plus reflected. The test checks expected pixels, transparent exterior regions, and temporary-surface cleanup.

Status: **Authored — unverified**. The test has not been executed.

## L1182 — fractional clip bounds at pixel-center edges (2026-12-18)

Added `TestFractionalClipBoundsAtPixelCenterEdges` to `clip_test.go`. It uses a fractional viewBox origin and a user-space clip rectangle whose lower and upper bounds coincide with destination pixel centers, checking the expected half-open inclusion behavior, an unclipped sibling, and temporary-surface accounting.

Status: **Authored — unverified**. The test has not been executed.



## L1183 — subpixel clip-edge movement across pixel centers (2026-12-18)

Added `TestClipEdgesStraddlingPixelCentersBySubpixelOffsets` to `clip_test.go`. Four cases place the lower or upper clip edge 0.01 user units on either side of a sampled pixel center. The assertions isolate geometric inclusion and intentionally make no antialiasing claim.

Status: **Authored — unverified**. The test has not been executed.

## L1184 — nested fractional viewport and transformed clip intersection (2026-12-18)

Added `TestNestedFractionalViewportIntersectsTransformedClip` to `clip_test.go`. It combines a nested SVG viewport with fractional origin, viewBox mapping, translated content, and a user-space clip path; assertions cover the intersection interior, viewport exterior, sibling rendering, and temporary-surface cleanup.

Status: **Authored — unverified**. The test has not been executed.



## L1185 — nested viewport clipping on all four sides (2026-12-18)

Added `TestNestedViewportFractionalOriginClipsAllFourEdges` to `clip_test.go`. The nested SVG viewport has a fractional origin; child geometry and its user-space clip extend beyond it. The test checks interior samples at all four edges, exterior samples, an outer sibling, and temporary-surface cleanup.

Status: **Authored — unverified**. The test has not been executed.



## L1186 — nested viewport clip allocation failure and retry (2026-12-18)

Added `TestNestedViewportClipAllocationFailureRestoresBudgetContext` to `clip_test.go`. The test applies synthetic pressure to the shared temporary-pixel budget while rendering a nested SVG viewport with an active clip, checks rejection and caller viewport/accounting restoration, then retries after clearing the pressure.

Status: **Authored — unverified**. The test has not been executed; runtime confirmation is still needed that the injected failure occurs at the intended nested clip allocation stage.



## L1187 — independent clip intermediate allocation rollback (2026-12-18)

Added `TestClipPathIntermediateAllocationFailuresRestoreBudgetAndRetry` to the existing `clip_test.go`. The regression independently exhausts the shared temporary-surface budget before the target layer allocation and before the clip-mask allocation. Each subtest verifies the expected `ErrTemporaryPixelLimit`, preservation of caller-owned pixel accounting and viewport context, and a successful retry that paints the clipped interior without painting outside the clip.

Status: **Authored — unverified**. The Go test has not been executed; the allocation-stage assumptions and cleanup behavior still require local runtime confirmation.


## L1188 — nested viewport and ClipPath multi-stage allocation rollback (2026-12-18)

Expanded the existing `clip_test.go` allocation regression to combine a nested SVG viewport with `overflow="hidden"` and a child user-space ClipPath. The test independently exhausts capacity at three successive surfaces: the nested viewport layer, the ClipPath target layer, and the ClipPath mask layer. Each subtest verifies `ErrTemporaryPixelLimit`, no destination-pixel commit, restoration of the caller's temporary-pixel baseline and viewport context, and a successful retry that respects both the child clip and nested viewport boundaries.

Status: **Authored — unverified**. The allocation order is derived from the current render pipeline; local Go execution is still required to confirm that each budget baseline fails at the intended surface.


## L1189 — nested viewport and descendant ClipPath inside referenced clip geometry (2026-12-18)

Added `TestClipSubtreeNestedViewportAndDescendantClipReuse` to the existing `clip_test.go`. The outer `clipPath` geometry contains a nested `svg` viewport with `overflow="hidden"`; a descendant rectangle inside that viewport references a second `clipPath`. Two separately painted targets reuse the same outer clip, checking exact red/blue interior pixels, transparent pixels outside the descendant clip, and complete temporary-surface release after rendering.

Status: **Authored — unverified**. The test exercises nested clip references during clip-mask geometry rendering; local Go execution is required to confirm the raster samples and reference-stack behavior.


## L1190 — descendant ClipPath allocation rollback under active outer references (2026-12-18)

Added `TestNestedClipSubtreeAllocationFailureUnwindsAllReferences` to `clip_test.go`. The fixture nests an overflow-clipped SVG viewport inside an outer ClipPath; a descendant rectangle references a second ClipPath. A synthetic budget allows the outer target surface, outer mask, nested viewport surface, and inner target surface, then rejects the inner mask allocation. The test checks that the destination remains unchanged, both clip-reference markers are removed, the caller's pixel accounting and viewport context are restored, and the same tree succeeds after removing synthetic pressure.

Status: **Authored — unverified**. The five-allocation sequence is derived from the current renderer path; execution is still required to confirm the exact failure point and retry pixels.


## L1191 — all nested clip-subtree allocation failure stages (2026-12-18)

Expanded `TestNestedClipSubtreeAllocationFailureUnwindsAllReferences` into table-driven subtests for five sequential one-pixel allocations: outer target layer, outer clip mask, nested SVG viewport surface, inner target layer, and inner clip mask. Each subtest leaves capacity for exactly the allocations before its named stage, expects `ErrTemporaryPixelLimit`, checks destination atomicity, exact restoration of caller pixel accounting, cleanup of both active ClipPath references, unchanged viewport context, and a successful retry of the same node tree.

Status: **Authored — unverified**. The test encodes the renderer's expected allocation order; run focused Go tests to confirm the stage boundaries rather than treating the table labels as execution evidence.


## L1192 — affine and fractional viewport composition in reused clip geometry (2026-12-18)

Added `TestNestedClipSubtreeFractionalViewportAndAffineReuse` to `clip_test.go`. The referenced outer ClipPath has an affine transform; its geometry contains a nested SVG viewport with fractional x/y origin and a transformed child rectangle that references a second ClipPath. Two differently colored target rows reuse the same outer definition. The regression compares normalized alpha masks, checks target-specific colors, rejects an empty result, and verifies all temporary surfaces are released.

Status: **Authored — unverified**. Pixel-edge behavior and the expected transform composition require execution and, ideally, comparison with an independent SVG implementation.


## L1193 — rotated nested clip bounds and sibling isolation (2026-12-18)

Added `TestNestedClipSubtreeRotatedNonUniformScaleViewportEdgesAndSibling` to `clip_test.go`. The fixture composes rotation and non-uniform scale on the outer ClipPath, nested SVG viewport, and child geometry, plus a rotated descendant ClipPath. The outer definition is reused by two differently colored target rows. The test compares normalized alpha masks, checks each target's color, probes surrounding pixels, confirms an unclipped sibling remains visible, and checks temporary-surface release.

Status: **Authored — unverified**. The focused Go test and independent pixel-edge comparison have not been run.


## L1194 — percentage nested viewport geometry under transformed clip reuse (2026-12-18)

Added `TestNestedClipSubtreePercentageViewportGeometryAndReuse` and `TestNestedClipSubtreeOmittedAndZeroViewportDimensions` to the existing `clip_test.go`. The first covers percentage x/y origins and width/height dimensions inside a nested SVG viewport rendered as referenced ClipPath geometry, with an affine transform on the outer ClipPath and reuse across disjoint red/blue targets. It checks viewport exterior samples, target-specific paint, and a following unclipped sibling. The second covers omitted dimensions (auto fallback to the containing viewport) and explicit zero width/height (non-rendering), including sibling isolation.

Status: **Authored — unverified**. The regressions are committed but have not been executed locally; no compile, gofmt, vet, or independent renderer result is claimed.



## L1195 — mapped parent viewBox percentage resolution (2026-12-18)

Added `TestNestedClipSubtreePercentageViewportWithMappedParentViewBox` to the existing `clip_test.go`. The containing SVG has a non-zero viewBox origin and non-uniform viewport mapping. The nested SVG uses percentage x/y/width/height and its own non-zero viewBox origin; its geometry is rendered inside a referenced ClipPath with an additional outer transform. The test probes all four viewport edges, an unclipped sibling, and temporary-surface cleanup.

Status: **Authored — unverified**. The regression is committed but has not been executed locally or compared against an independent SVG renderer.



## L1196 — invalid and negative nested viewport dimensions (2026-12-18)

Added `TestNestedClipSubtreeInvalidAndNegativeViewportDimensions` to the existing `clip_test.go`. It covers negative numeric width/height, negative `calc()`, invalid length tokens, and non-finite `NaN`/`Infinity` tokens in nested SVG viewport dimensions. Every case checks fallback viewport rendering through a referenced ClipPath, following-sibling isolation, and temporary-surface release.

Status: **Authored — unverified**. The regression is committed but has not been executed locally or compared against an independent SVG renderer.


## L1197 — nested clip reuse restores caller state (2026-12-18)

Added `TestNestedClipSubtreeReuseRestoresCallerReferenceAndViewportState` to the existing `clip_test.go`. The test reuses an outer ClipPath containing a nested SVG viewport and descendant ClipPath across separate red/blue targets. After each render it checks preservation of a caller-owned clip-stack entry and viewport dimensions/origin, zero outstanding temporary pixel reservations, and correct target isolation.

Status: **Authored — unverified**. The regression is committed but has not been executed locally or compared against an independent SVG renderer.


## L1198 — nested viewport custom properties and invalid computed values (2026-12-18)

Added `TestNestedClipSubtreeViewportCustomPropertiesAndInvalidComputedValues` to the existing `clip_test.go`. It covers inherited and local custom properties used by nested SVG x/width/height, missing and cyclic variables, the initial-value fallback for invalid-at-computed-value-time viewport values, sibling isolation, and temporary-surface release.

Status: **Authored — unverified**. The regression is committed but has not been executed locally or compared against an independent SVG renderer.


## L1199 — nested viewport overflow with transformed clip references (2026-12-18)

Added `TestNestedClipSubtreeOverflowOverrideAndTransformedReuse` to the existing `clip_test.go`. It compares nested SVG `overflow="hidden"` and `overflow="visible"` under an affine transform on each referenced ClipPath, checking viewport-edge clipping versus overflow painting, transformed placement, target-row isolation, and temporary-surface release.

Status: **Authored — unverified**. The regression is committed but has not been executed locally or compared against an independent SVG renderer.


## L1200 — custom-property percentages under fractional viewport transforms (2026-12-18)

Added `TestNestedClipSubtreeCustomPropertyPercentagesWithFractionalTransform` to the existing `clip_test.go`. It resolves nested SVG x/y/width/height percentages through inherited CSS custom properties, composes the viewport with a fractional ClipPath translation, and reuses the clip definition on red/blue targets while checking matching alpha masks, color isolation, an outside point, and temporary-surface release.

Status: **Authored — unverified**. The regression is committed but has not been executed locally or compared against an independent SVG renderer.


## L1201 — inherited clip geometry across nested viewport levels (2026-12-18)

Added `TestNestedClipSubtreeInheritedFillAndOverflowAcrossViewportLevels` to the existing `clip_test.go`. The regression composes inherited fill, a nested ClipPath reference, and two nested SVG viewports. Its four-case overflow matrix checks independent `hidden`/`visible` behavior at each viewport boundary, excluded exterior pixels, following-sibling isolation, and temporary-surface release.

Status: **Authored — unverified**. The regression is committed but has not been executed locally or compared against an independent SVG renderer.


## L1202 — percentage geometry and non-zero viewBox composition (2026-12-18)

Added `TestNestedClipSubtreePercentagesInheritedClipAndNonZeroViewBox` to the existing `clip_test.go`. It combines percentage nested viewport geometry, non-zero parent and child viewBox origins, inherited fill, a descendant `userSpaceOnUse` clip, and a fractional transform on the containing ClipPath. Pixel assertions cover the transformed intersection, inner-clip exclusion, viewport exterior, sibling isolation, and temporary-surface release.

Status: **Authored — unverified**. The regression is committed but has not been executed locally or compared against an independent SVG renderer.


## L1204 — preserveAspectRatio nested ClipPath viewport mappings (2026-12-18)

Added `TestNestedClipViewportPreserveAspectRatioMapping` to the consolidated `clip_test.go` suite. Covers nested viewport `xMidYMid meet`, `none`, and `xMidYMid slice` with a non-square viewport/viewBox ratio. Pixel probes check letterboxing, non-uniform scaling, slice cropping, overflow clipping, sibling isolation, and temporary-surface release.

Status: **Authored — unverified**. The regression is committed but has not been executed locally or compared against an independent SVG renderer.


## L1205 — all nine preserveAspectRatio meet alignments (2026-12-18)

Added `TestNestedClipViewportPreserveAspectRatioAllMeetAlignments` to the consolidated `clip_test.go`. It covers all nine x/y alignment positions with separate horizontal and vertical letterbox fixtures, pixel-level placement/transparency checks, and temporary-surface release assertions.

Status: **Authored — unverified**. The test is committed but has not been executed locally or checked against an independent SVG renderer.


## L1206 — all nine preserveAspectRatio slice alignments (2026-12-18)

Added `TestNestedClipViewportPreserveAspectRatioAllSliceAlignments` to `clip_test.go`. The matrix covers all nine alignment values while testing horizontal and vertical crop axes independently, with pixel probes for leading/center/trailing crop behavior and temporary-surface release.

Status: **Authored — unverified**. The test is committed but has not been executed locally. The planned `defer` parser coverage remains open pending inspection of parser behavior.


## L1207 — preserveAspectRatio parser grammar (2026-12-18)

Inspected `engine.go`'s `parsePreserveAspectRatio` implementation and added `TestNestedClipPreserveAspectRatioParserGrammar` to `clip_test.go`. The test covers defaults, align-only values, meet/slice, `none`, whitespace normalization, and invalid extra or unsupported tokens. It explicitly asserts that `defer` is currently rejected; no support is claimed.

Status: **Authored — unverified**. The regression is committed but has not been executed locally.


## L1208 — composed nested viewport and descendant ClipPath

Added `TestNestedClipViewportPercentagesViewBoxPreserveAspectRatioAndTransformedDescendant` to the consolidated `clip_test.go`. The fixture composes percentage viewport geometry, non-zero root and nested viewBox origins, `preserveAspectRatio="none"`, a fractional descendant transform, and a nested user-space ClipPath. It checks retained/excluded regions, a following sibling, and temporary-surface release.

Status: **Authored — unverified**. Pixel expectations have not been executed or cross-checked against an independent renderer.


## L1209 — meet/slice nested viewport composition

Added `TestNestedClipViewportPercentagesMeetSliceAndTransformedDescendant` to `clip_test.go`. It combines percentage viewport dimensions, non-zero root/nested viewBox origins, two distinct meet/slice alignments, a fractional descendant transform, and a nested user-space ClipPath. Assertions cover retained content, exterior transparency, sibling isolation, and temporary-surface cleanup.

Status: **Authored — unverified**; the test has not been executed locally.


## L1210 — computed preserveAspectRatio CSS cascade

Added `TestNestedClipPreserveAspectRatioComputedCSSCascadeAndFallback` to `clip_test.go`. It covers presentation attributes, stylesheet and inline cascade, important precedence, custom-property substitution, explicit inheritance, unset, and invalid winning declarations falling back to the initial mapping instead of revealing lower-priority presentation hints.

Status: **Authored — unverified**. This is a computed-value unit test; pixel-level rendering integration is still outstanding.


## L1211 — rendered computed preserveAspectRatio coverage

Added `TestNestedClipPreserveAspectRatioComputedCSSChangesRenderedViewportMask` to `clip_test.go`. It verifies that stylesheet and custom-property computed alignments change actual nested viewport ClipPath pixels, and that an invalid winning CSS value uses the initial centered mapping rather than the presentation attribute. It also checks exterior transparency and temporary-surface cleanup.

Status: **Authored — unverified**; execution remains pending.


## L1212 — nested viewport overflow and descendant ClipPath independence (2026-12-18)

Added `TestNestedClipViewportOverflowIndependentOfDescendantClip` to the existing `clip_test.go`. The test compares `overflow="hidden"` and `overflow="visible"` for nested SVG viewports using both `xMidYMid meet` and `xMidYMid slice`. It verifies that visible viewport overflow does not bypass a descendant user-space ClipPath, and checks sibling isolation and temporary-surface cleanup.

Status: **Authored — unverified**. Tests have not been executed locally or compared with an independent SVG renderer.


## L1213 — rendered inline and important preserveAspectRatio cascade (2026-12-18)

Added `TestNestedClipPreserveAspectRatioRenderedInlineAndImportantCascade` to the existing `clip_test.go`. It verifies that inline-style alignment affects nested viewport clip pixels and that a stylesheet `!important` declaration outranks a normal inline declaration. The regression also checks excluded pixels, following-sibling isolation, and temporary-surface cleanup.

Status: **Authored — unverified**. Local execution and independent renderer comparison remain pending.


## L1214 — invalid computed mapping with nested overflow and child clipping (2026-12-18)

Added `TestNestedClipInvalidPreserveAspectRatioFallbackWithOverflowAndChildClip` to the existing `clip_test.go`. The test combines an invalid winning stylesheet declaration, a lower-priority presentation attribute, nested SVG overflow modes, and a descendant user-space ClipPath. Pixel probes verify fallback to the initial centered meet mapping, continued child clipping, sibling isolation, and temporary-surface cleanup.

Status: **Authored — unverified**. Local execution and independent renderer comparison remain pending.


## L1215 — preserveAspectRatio malformed token boundaries (2026-12-18)

Added `TestNestedClipPreserveAspectRatioMalformedTokenBoundaries` to the existing `clip_test.go`. The parser boundary matrix covers duplicate alignment/mode tokens, extra tokens, malformed separators, invalid mode names, misplaced `defer`, and valid whitespace-separated forms. No unsupported grammar was enabled.

Status: **Authored — unverified**. Local execution remains pending.


## L1216 — nested SVG overflow inheritance and reset (2026-12-18)

Added `TestNestedSVGViewportOverflowInheritanceAndReset` to `clip_test.go`. It characterizes explicit CSS `inherit` from hidden/visible ancestors, child-level visible/hidden overrides, and the default clipping behavior of an unset nested SVG viewport. It also checks the parsed parent relationship.

Status: **Authored — unverified**. Local execution remains pending.


## L1217 — shared nested-viewport ClipPath reuse (2026-12-18)

Added `TestNestedViewportClipPathReuseAcrossTargets` to `clip_test.go`. Two graphics targets reference the same user-space ClipPath containing a nested SVG viewport with overflow clipping. The test checks the expected topmost interior color, transparent pixels outside the shared mask, and temporary-surface cleanup.

Status: **Authored — unverified**. Local execution remains pending.


## L1218–L1219 — shared nested viewport ClipPath state isolation (2026-12-18)

Added two cases to `clip_test.go`:

- `TestNestedViewportClipPathReuseTransformOpacityIsolation` checks a transformed/translucent first consumer against an unchanged second consumer using the same ClipPath.
- `TestNestedViewportClipPathReuseReversePaintOrder` verifies reversed stacking order does not mutate the shared clipping mask.

Both are **Authored — unverified**; local execution remains pending.


## L1220 — shared ClipPath target-local unit resolution (2026-12-18)

Added two tests to `clip_test.go`:

- `TestSharedObjectBoundingBoxClipPathResolvesPerTarget` checks normalized clip geometry against targets of different dimensions and a translated target.
- `TestSharedUserSpaceClipPathResolvesInTargetUserSpace` checks the same user-space geometry reused inside translated groups.

Status: **Authored — unverified**. Local execution remains pending.


## L1221 — shared nested viewport and ClipPath intersection (2026-12-18)

Added `TestSharedClipPathNestedViewportOverflowIntersection` to `clip_test.go`. It combines nested SVG viewport overflow clipping with a descendant ClipPath, then reuses the composed clip on two targets and checks interior and exterior pixels.

Status: **Authored — unverified**. Local execution remains pending.


## L1222 — shared nested ClipPath under target transforms (2026-12-18)

Added `TestSharedNestedViewportClipPathAcrossTargetTransforms` to `clip_test.go`. It reuses a nested-viewport user-space ClipPath under translated, scaled, and rotated consumers and checks interior/exterior pixels plus temporary-surface cleanup.

Status: **Authored — unverified**. Local execution remains pending.


## L1223 — two-level nested viewport overflow (2026-12-18)

Added `TestSharedClipPathTwoLevelViewportOverflowAndReuse` to `clip_test.go`. It nests an explicitly visible inner SVG viewport inside an outer hidden viewport, reuses the shared clip, and checks the outer clipping boundary and temporary-surface cleanup.

Status: **Authored — unverified**. Local execution remains pending.


## L1224 — transformed shared viewport/ClipPath intersection (2026-12-18)

Added `TestSharedNestedViewportClipIntersectionAcrossTransformsAndPaintOrder` to the existing `clip_test.go`. Two transformed consumers reuse one ClipPath composed from a nested hidden SVG viewport and a descendant ClipPath. The test compares the complete alpha mask before and after reversing paint order, confirms both transformed regions paint, and checks temporary-surface cleanup.

Status: **Authored — unverified**. Local execution and independent-renderer comparison remain pending.


## L1225 — nested viewport overflow inheritance matrix (2026-12-18)

Added `TestSharedClipPathNestedViewportOverflowInheritanceMatrix` to `clip_test.go`. The table covers inherited, explicit visible/hidden, and unset inner overflow under hidden, visible, and unset outer overflow. Each case renders two consumers of the same ClipPath and checks the complete horizontal mask plus temporary-surface cleanup.

Status: **Authored — unverified**. Local execution remains pending.


## L1226 — shared nested ClipPath allocation failure and retry (2026-12-18)

Added `TestSharedNestedClipPathSecondConsumerAllocationFailuresAndRetry` to `clip_test.go`. Ten failure boundaries span the two consumers: the first consumer's nested clip pipeline and the second consumer's pipeline after the first has already committed. The test verifies destination atomicity for the failing target, preservation of the earlier sibling, reference-scope cleanup, viewport-context restoration, temporary-pixel baseline restoration, and successful reuse after retry.

Implementation note: the current renderer has no independent ClipPath result cache. The regression therefore verifies the actual mutable state present in this path (clip reference scopes, active scope count, viewport context, and surface reservations) rather than asserting a nonexistent cache rollback.

Status: **Authored — unverified**. Local execution remains pending.


## L1227 — three-level nested viewport mapping and shared ClipPath (2026-12-18)

Added `TestThreeLevelNestedClipPathPreserveAspectRatioSharedConsumers` to `clip_test.go`. Four mapping combinations exercise meet, slice, and none across three nested SVG viewport levels. Two transformed consumers reuse the same ClipPath; the test compares the full alpha mask after reversing paint order, confirms that the nested overflow chain constrains the result, and checks temporary-surface cleanup.

Status: **Authored — unverified**. Local execution remains pending.


## L1228 — three-level degenerate viewport isolation (2026-12-18)

Added `TestThreeLevelNestedClipPathDegenerateViewportIsolation` to `clip_test.go`. The table covers zero width/height at the middle and innermost viewport levels, plus negative and non-finite dimensions at both levels. Zero-sized viewports must suppress the clipped subtree; invalid dimensions are checked against the renderer's existing fallback behavior. Each case uses two shared ClipPath consumers followed by an unclipped sibling, and verifies temporary-resource/reference-scope cleanup.

Status: **Authored — unverified**. Local execution remains pending.


## L1229 — three-level percentage viewport mapping (2026-12-18)

Added `TestThreeLevelNestedClipPathPercentageGeometryAndViewportOrigins` in `clip_test.go`. It combines percentage x/y/width/height across three nested SVG viewports, non-zero parent viewBox origins, and three mixed preserveAspectRatio configurations. Shared ClipPath consumers are rendered in both paint orders; complete alpha masks, bounded/non-empty output, and temporary-resource/reference-scope cleanup are checked.

Status: **Authored — unverified**. Local execution remains pending.


## L1230 — three-level viewport overflow matrix (2026-12-18)

Added `TestThreeLevelNestedClipPathOverflowPerLevelMatrix` to `clip_test.go`. It covers all-visible, each individual viewport hidden, each pair hidden, and all three hidden. Every hidden combination is compared pixel-by-pixel with the all-visible reference: the mask must remain non-empty, be a strict subset, and have contained 2D bounds. The same ClipPath is consumed by two sibling targets, and resource/reference-scope cleanup is checked.

Status: **Authored — unverified**. Local execution remains pending.


## L1231 — nested transform composition and viewport restoration (2026-12-18)

Added `TestThreeLevelNestedClipPathTransformCompositionRestoresViewportContext` to `clip_test.go`. It composes three nested viewport transforms, percentage geometry, non-zero viewBox origins, mixed preserveAspectRatio, and a transformed shared ClipPath. Repeated successful renders compare every output pixel and verify caller viewport/resource restoration. A forced temporary-pixel allocation failure checks destination atomicity and restoration of caller counters, viewport dimensions/origins, and reference scopes.

Status: **Authored — unverified**. Local execution remains pending.


## L1232 — nested percentage viewport overflow inheritance/reset (2026-12-18)

Added `TestNestedClipPathPercentageViewportOverflowInheritancePixelEdges` to the existing `clip_test.go`. The regression combines percentage-sized outer and inner SVG viewports inside a user-space ClipPath. Its table checks inner `overflow:inherit`, explicit `hidden`, and explicit `visible` under an outer hidden viewport. Pixel probes distinguish the inner viewport edge from the outer viewport edge, verifying that visible overflow may escape the inner viewport but never the outer one. Temporary-surface and reference-scope cleanup are also checked.

Status: **Authored — unverified**. The test has not been executed locally; no Go test, vet, CI, or independent renderer success is claimed.

Next L1233: test viewport-origin and percentage-basis restoration when an error occurs inside nested ClipPath recursion, including a following percentage-sized sibling. Keep the regression in `clip_test.go`.


## L1233 — nested ClipPath failure restores percentage viewport basis (2026-12-18)

Added `TestNestedClipPathDescendantFailureRestoresPercentageViewportBasis` to the existing `clip_test.go`. The fixture combines two nested SVG viewports, non-zero viewBox origins, mixed `preserveAspectRatio`, a shared user-space ClipPath consumer, and a following percentage-sized root sibling. A forced temporary-pixel allocation failure verifies destination atomicity, preservation of caller pixel accounting, reference-scope cleanup, and restoration of caller viewport dimensions/origins. A clean retry is compared pixel-for-pixel with a clean baseline, and the following blue percentage sibling is probed explicitly.

Status: **Authored — unverified**. No local Go execution, vet, CI, or independent renderer comparison is claimed.

Next L1234: exercise descendant parse/reference-resolution or render errors that occur after at least one nested viewport scope has been entered, then verify a following percentage-sized sibling and a second independent ClipPath consumer remain isolated. Keep tests grouped in `clip_test.go`.


## L1234 — shared nested percentage ClipPath later-consumer failure isolation (2026-12-18)

Added `TestSharedNestedPercentageClipPathLaterConsumerFailureIsolation` to `clip_test.go`. Two sibling consumers share a ClipPath containing two percentage-sized nested SVG viewports with non-zero viewBox origins. Synthetic temporary-pixel budget pressure is intended to let the first consumer commit and fail the later consumer. The test checks preservation of the first consumer's pixel, caller pixel accounting, viewport dimensions/origins, clip recursion state and reference scopes, then removes the synthetic pressure and verifies a successful retry where the second consumer paints.

Status: **Authored — unverified**. The allocation boundary is based on the nested render's expected allocation sequence and must be confirmed by running the focused test; adjust the boundary if runtime allocation behavior differs. No local Go test, vet, CI, or independent renderer result is claimed.

Next L1235: cover recursive ClipPath reference-cycle handling when the cycle is reached beneath nested percentage viewports; verify deterministic termination, sibling/consumer isolation, and complete restoration of viewport and reference state. Keep tests grouped in `clip_test.go`.


## L1235 — recursive ClipPath references beneath nested percentage viewports (2026-12-18)

Added `TestNestedPercentageViewportClipReferenceCycleIsolatedFromSiblings` to `clip_test.go`. The outer and inner user-space ClipPaths reference each other, with the cycle reached through nested percentage-sized SVG viewports, non-zero viewBox origins, and overflow clipping. Two consumers exercise reuse of the cyclic outer definition; a later ordinary percentage-sized sibling verifies traversal continues. The test checks fail-closed pixels, deterministic repeated rendering, temporary/reference resource release, and restoration of caller viewport dimensions/origins.

Status: **Authored — unverified**. Focused Go tests have not been run in this environment; pixel expectations and runtime behavior still require execution.

Next L1236: exercise recursive reference cycles combined with transformed ClipPaths and mixed preserveAspectRatio mappings; verify that transform/viewport state is restored and a valid independent ClipPath consumer remains unaffected.


## L1236 — transformed recursive ClipPath cycles with mixed viewport mappings (2026-12-18)

Added `TestTransformedClipCycleUnderMixedViewportMappingsPreservesIndependentConsumer` to `clip_test.go`. The mutual outer/inner ClipPath cycle now combines ClipPath transforms (translation, rotation, scale) with nested percentage SVG viewports using different `preserveAspectRatio` modes (`meet`, `slice`, and differing alignments). A separate transformed valid ClipPath consumer and a following percentage-sized blue sibling check that the cycle does not poison unrelated rendering. The test also checks deterministic output, temporary/reference resource cleanup, and restoration of caller viewport dimensions/origins.

Status: **Authored — unverified**. Focused Go tests have not been run; transformed pixel bounds and the independent consumer's sample pixel require runtime confirmation.

Next L1237: broaden transformed cycle coverage across target-level transforms and transform ordering (translate/rotate/scale combinations), then verify clip geometry remains stable across consumer paint order and repeated rendering.


## L1237 — target transforms and cyclic ClipPath paint-order isolation (2026-12-18)

Added `TestTargetTransformsWithCyclicClipArePaintOrderIndependent` to `clip_test.go`. Two targets apply different transforms while sharing a mutually recursive, transformed ClipPath graph beneath nested percentage SVG viewports. The test renders the cyclic consumers in both paint orders and compares the complete output pixel-by-pixel. An independent target-transformed valid ClipPath consumer and a following percentage-sized sibling check isolation. It also verifies temporary/reference resource cleanup and caller viewport restoration.

Status: **Authored — unverified**. The test has not been run; confirm parser/render support for the transform fixture and validate the yellow/blue sample coordinates with the focused Go test.

Next L1238: extend the transform-cycle matrix to target transform order variants (translate→rotate→scale versus scale→rotate→translate) and verify equivalent expected geometry where transforms are mathematically equivalent, alongside non-equivalent control cases.


## L1238 — equivalent target transform-order coverage around ClipPath cycles (2026-12-18)

Added `TestEquivalentTargetTransformOrdersRemainStableAroundClipCycle` to `clip_test.go`. It compares two transform lists whose composed matrices are mathematically equal (`translate(2 1) scale(2)` and `scale(2) translate(1 0.5)`), checks that a deliberately different ordering produces a distinct matrix and rendered output, and performs the comparison while a mutual ClipPath reference cycle is present. An independent valid clipped target and a later percentage-sized blue sibling check that the cycle does not poison subsequent rendering. Resource cleanup and caller viewport restoration are asserted.

Status: **Authored — unverified**. The focused Go test has not been run; confirm actual rasterized yellow coverage and blue sample coordinates.

Next L1239: cover transform-list parsing and composition edge cases at the ClipPath boundary, including matrix(), skewX/skewY, centered rotation, and malformed/non-finite transform rejection without reference-state leakage.


## L1239 — ClipPath affine transform function coverage (2026-12-18)

Added two tests to `clip_test.go`: `TestClipPathMatrixSkewAndCenteredRotationTransforms` exercises `matrix()`, `skewX()`, `skewY()`, and centered `rotate(angle cx cy)` on independent ClipPaths while a separate mutual-reference cycle is present. It checks expected painted colors by region and verifies resource/viewport restoration. `TestInvalidClipPathTransformsDoNotLeakReferenceState` checks malformed arity, non-finite numeric input, and invalid transform-list separators; parser- or renderer-level rejection is accepted, and renderer-level rejection must restore caller state.

Status: **Authored — unverified**. No Go test execution has been performed; confirm transformed pixel regions and the error path against the actual renderer.

Next L1240: exercise transform failures after partial ClipPath traversal and after a sibling has already painted, ensuring destination atomicity, reference-stack cleanup, and successful subsequent rendering.


## L1252 — descendant opacity versus ancestor group opacity in nested-use bounds (2026-12-18)

Added `TestNestedUseObjectBoundingBoxClipSeparatesDescendantAndGroupOpacity` to `clip_test.go`. The fixture compares a zero-opacity rectangle with the same rectangle wrapped in a zero-opacity group. It requires pixel-identical output, confirms the invisible geometry still contributes to the compound objectBoundingBox through two differently scaled nested-use instances, and checks a later independent clipped sibling.

Status: **Authored — unverified**. No local Go execution or independent renderer comparison is claimed.

Next L1253: exercise a zero-opacity group containing overlapping visible siblings, separating one-time group compositing from per-descendant opacity while retaining geometric bounds. Keep the regression in `clip_test.go`.

## L1253 — nested-use group opacity with overlapping descendants (2026-12-18)

Added `TestNestedUseObjectBoundingBoxGroupOpacityCompositesOverlappingSiblingsOnce` to `clip_test.go`. It compares opacity on a containing group with opacity independently applied to two overlapping descendants. The overlap alpha distinguishes one-time group compositing from stacked descendant compositing; a non-painting purple descendant still extends the referenced subtree's objectBoundingBox and determines the half-clip boundary. A later independent clipped sibling checks isolation.

Status: **Authored — unverified**. Focused Go execution and independent renderer comparison have not been performed.

Next L1254: repeat group-opacity/objectBoundingBox behavior through differently transformed nested `<use>` instances, checking per-instance geometric bounds and compositing isolation. Keep tests grouped in `clip_test.go`.

## L1254 — instance-local bounds and group opacity through nested use (2026-12-18)

Added `TestNestedUseGroupOpacityObjectBoundsAreInstanceLocal` to `clip_test.go`. The same referenced subtree is painted through unscaled and translated/scaled nested-`<use>` instances. Pixel assertions verify that objectBoundingBox clipping maps independently for each instance, that both overlapping group-opacity regions retain approximately half alpha, and that content outside each instance's normalized half-bound remains transparent. A later independent clipped sibling checks state isolation.

Status: **Authored — unverified**. Focused Go execution and independent renderer comparison have not been performed.

Next L1255: compare clipPath on the outer use target with clipPath inside the referenced content beneath nested group opacity; assert ordering through overlap and boundary pixels. Keep tests grouped in `clip_test.go`.

## L1255 — target clip versus referenced-content clip ordering (2026-12-18)

Added `TestNestedUseGroupOpacityIntersectsTargetAndReferencedContentClips` to `clip_test.go`. The test renders target-only, referenced-content-only, and combined clip cases. It checks that the combined output is limited to the intersection of the two user-space clip windows, that neither clip alone can explain the combined boundary, and that overlapping descendants under nested 50% group opacity produce a single group composite in the surviving region.

Status: **Authored — unverified**. Focused Go execution and independent renderer comparison have not been performed.

Next L1256: use distinct objectBoundingBox frames for target-level and referenced-content clips through transformed nested-use instances with non-zero geometry origins. Keep related tests in `clip_test.go`.

## L1256 — distinct target/content objectBoundingBox frames (2026-12-18)

Added `TestNestedUseTargetAndContentObjectBoundsUseDistinctFrames` to `clip_test.go`. The inner clipped group has a non-zero-origin geometric frame [10,20], while a sibling in the outer referenced subtree expands the target frame to [10,40]. Both use objectBoundingBox half-clips, so the test distinguishes the resulting intervals. It exercises an unscaled instance and a translated/scaled instance, with target-only, content-only, and combined controls plus pixel assertions for the intersection and excluded remainder.

The L1255 fixture's generated group start tag was also corrected so its optional clip-path attribute is emitted inside the opening tag.

Status: **Authored — unverified**. Local Go tests and independent renderer comparison remain outstanding.

Next L1257: reuse the same referenced subtree through multiple nested consumers with distinct transforms and clip combinations, checking per-consumer geometry and compositing-surface isolation. Keep related cases grouped in `clip_test.go`.

## L1257 — shared nested-use consumer isolation (2026-12-18)

Added `TestSharedNestedUseConsumersKeepClipAndOpacityStateInstanceLocal` to `clip_test.go`. Two differently transformed `<use>` consumers share one nested referenced subtree, including an internal objectBoundingBox clip and an independent target-level objectBoundingBox clip. Pixel probes check the per-instance painted overlap, one-time group opacity, clipped regions, and that a later independent sibling remains opaque and unclipped.

Status: **Authored — unverified**; local Go execution and independent renderer comparison remain outstanding.

Next L1258: cover empty and degenerate descendant geometry around valid objectBoundingBox consumers, and establish the implementation's behavior for non-finite inputs without assuming malformed SVG is valid.

## L1258 — empty and contained degenerate geometry (2026-12-18)

Added `TestNestedUseObjectBoundsIgnoreEmptyAndContainedDegenerateDescendants` to `clip_test.go`. It compares a baseline nested-use render with an otherwise identical tree containing an empty group, empty path, zero-area rectangle, and zero-length path, all contained within the already established non-zero geometry frame. Every pixel is compared, with explicit checks for the surviving half-clip and one-time group-opacity alpha. Keeping degenerate geometry inside the existing frame avoids assuming that an outlying zero-area shape is necessarily omitted from a geometric bounding box.

Status: **Authored — unverified**; local Go execution remains pending.

Next L1259: exercise an empty/degenerate consumer beside a valid consumer of shared content, ensuring per-instance geometry and compositing isolation.

## L1259 — empty shared consumer isolation (2026-12-18)

Added `TestNestedUseEmptyConsumerDoesNotContaminateValidSharedConsumer` to `clip_test.go`. The test compares a valid nested-use instance against an otherwise identical render with an additional zero-scale `<use>` of the same referenced subtree and objectBoundingBox clip. It compares every output pixel and checks that the valid instance retains its expected half-clip and group-opacity result.

Status: **Authored — unverified**; local Go execution remains pending.

Next L1260: characterize clipping for a referenced instance whose complete geometry is empty, without assuming an unspecified objectBoundingBox fallback.

## L1260 — objectBoundingBox clipping for empty references (2026-12-18)

Added `TestObjectBoundsClipOnCompletelyEmptyReferencedInstances` to `clip_test.go`. Cases cover an empty group/path, zero-area and zero-length geometry, and nested references to empty content, each used with an `objectBoundingBox` clip. Assertions are intentionally limited to successful rendering with no painted pixels; no unspecified fallback bounding-box mapping is presumed.

Status: **Authored — unverified**; local Go execution remains pending.

Next L1261: compare empty and valid-geometry consumers of shared referenced content for instance-local clipping and compositing.


## L1261 — empty and valid shared-reference consumers (2026-12-18)

Added `TestEmptyAndValidSharedReferenceConsumersRemainIsolated` to `clip_test.go`. The same referenced subtree is instantiated as a valid consumer and a zero-scale empty consumer, each with an `objectBoundingBox` clip. The test compares the valid-only baseline with both traversal orders (empty first and empty last) using a full-raster comparison, then anchors the valid consumer's half-clip edge and group-opacity output.

Status: **Authored — unverified**; local Go execution remains pending.

Next L1262: vary zero-scale transform composition and nested-use placement only where it exercises a distinct instance-local bounds/state path.


## L1262 — reordered and nested empty-consumer transforms (2026-12-18)

Added `TestEmptySharedConsumersWithNestedAndReorderedTransformsRemainIsolated` to `clip_test.go`. It compares the valid-only baseline against four empty-consumer forms: zero scale after translation, reversed transform-list order, zero scale on an outer nested-use instance, and zero scale inherited from a transformed wrapper around a nested use. Every output pixel must remain unchanged in the valid consumer's scene.

Status: **Authored — unverified**; local Go execution remains pending.

Next L1263: share referenced geometry between an empty consumer and a valid consumer using distinct ClipPath definitions, checking per-consumer resource selection and objectBoundingBox mapping.


## L1263 — distinct ClipPath resources across empty and valid consumers (2026-12-18)

Added `TestEmptyAndValidSharedConsumersKeepDistinctClipPathsIsolated` to `clip_test.go`. The valid instance uses a half-width objectBoundingBox ClipPath while a zero-scale empty instance of the same referenced subtree uses a separate quarter-width ClipPath. Empty-first and empty-last scenes are compared pixel-for-pixel against the valid-only baseline, with explicit checks of the valid half-clip boundary and group-opacity output.

Status: **Authored — unverified**; local Go execution remains pending.

Next L1264: repeat distinct-resource isolation through nested referenced content, then review for semantic gaps rather than adding redundant transform permutations.


## L1264 — nested referenced content with distinct ClipPaths (2026-12-18)

Added `TestNestedSharedConsumersKeepDistinctClipPathsIsolated` to `clip_test.go`. The shared geometry is reached through an additional referenced group containing a nested `<use>`. The valid consumer uses a half-width objectBoundingBox ClipPath while the zero-scale empty consumer uses a separate quarter-width ClipPath. Both consumer orders are compared pixel-for-pixel against the valid-only baseline.

Status: **Authored — unverified**; local Go execution remains pending.

Next L1265: review L1258–L1264 for redundant permutations, then select the next genuine SVG protocol gap rather than increasing test count without new semantic coverage.


## L1265 — review of recent empty-instance coverage (2026-12-18)

Reviewed L1258–L1264 for overlap. Empty/contained-degenerate geometry (L1258) and wholly empty referenced frames (L1260) represent distinct bbox conditions. Shared consumers with common ClipPath state (L1261), reordered/nested transform entry paths (L1262), distinct resource definitions (L1263), and nested referenced resource resolution (L1264) retain separate test value, although their full-raster comparison pattern is intentionally reused. Identified distinct `clipPathUnits` coordinate systems as the next semantic axis instead of adding another transform-only permutation.

Review status: source/test inventory reviewed; no Go execution or cross-renderer comparison performed.

## L1266 — distinct clipPathUnits across shared consumers (2026-12-18)

Added `TestSharedConsumersWithDifferentClipPathUnitsRemainIsolated` to `clip_test.go`. The valid consumer uses an `objectBoundingBox` half-width ClipPath; the empty zero-scale consumer uses a separate `userSpaceOnUse` ClipPath. Empty-first and empty-last scenes are compared pixel-for-pixel with the valid-only baseline, including explicit valid clip interior/exterior and opacity checks.

Status: **Authored — unverified**; local Go execution remains pending.

Next L1267: exercise both units modes with non-empty consumers so each coordinate system's actual mapping is independently verified.


## L1267 — active mappings for both clipPathUnits modes (2026-12-18)

Added `TestNonEmptySharedConsumersMapDifferentClipPathUnitsIndependently` to `clip_test.go`. Two non-empty uses of the same geometry are clipped independently: one by a half-width `objectBoundingBox` rectangle and one by a matching `userSpaceOnUse` rectangle in user coordinates. Interior and excluded-half probes verify both mappings are active and spatially distinct.

Status: **Authored — unverified**; local Go execution remains pending.

Next L1268: inspect the package's declared SVG target and parser support before adding coverage for any ClipPath transform attribute; do not attribute later-version syntax to SVG 1.1.


## L1268 — SVG 2 ClipPath transform in userSpaceOnUse (2026-12-18)

Source inspection confirms that the renderer composes the target transform into the clip base and then applies the ClipPath node transform before rendering clip geometry. Existing L719 coverage tests this mechanism with `objectBoundingBox`; added `TestClipPathUserSpaceTransformComposesWithTargetTransform` to `clip_test.go` for the complementary `userSpaceOnUse` coordinate mode, with independent target and clip translations and absolute interior/exterior pixel probes.

Specification scope: the ClipPath element `transform` attribute is tracked as **SVG 2** behavior, not an SVG 1.1 requirement.

Status: **Authored — unverified**; local Go execution and independent SVG 2 renderer comparison remain pending.

Next L1269: exercise non-commuting target and ClipPath transforms with asymmetric geometry to verify composition order.


## L1269 — non-commuting target and ClipPath transforms (2026-12-18)

Added `TestClipPathRotationComposesWithTranslatedTargetInUserSpace` to `clip_test.go`. A 90-degree ClipPath rotation around an asymmetric rectangle is composed with an independent target translation. Its complete raster is compared against explicitly rotated user-space clip geometry under the same target transform, with absolute interior/exterior probes.

Specification scope: SVG 2 ClipPath element transform behavior; not counted as an SVG 1.1 requirement.

Status: **Authored — unverified**; local Go execution and independent SVG 2 renderer comparison remain pending.

Next L1270: compare non-uniform ClipPath transformation under objectBoundingBox units with equivalent explicit userSpaceOnUse geometry.


## L1270 — non-uniform objectBoundingBox ClipPath transform (2026-12-18)

Added `TestClipPathObjectBoundingBoxNonUniformTransformMatchesUserSpace` to `clip_test.go`. It applies `scale(0.5 0.75)` to normalized clip geometry on a non-square target, compares the entire raster with the equivalent explicit userSpaceOnUse rectangle, and checks absolute interior/exterior points.

Specification scope: SVG 2 ClipPath element transform behavior; not counted as an SVG 1.1 requirement.

Status: **Authored — unverified**; local Go execution and independent SVG 2 renderer comparison remain pending.

Next L1271: test malformed and unsupported ClipPath transform values for deterministic failure behavior and state cleanup.


## L1271 — ClipPath transform validation (2026-12-18)

Added `TestClipPathTransformRejectsMalformedAndUnsupportedValues` to `clip_test.go`. The public `Render` API is exercised with malformed numeric input, wrong function arity, a non-finite matrix component, and an unsupported transform function. Every case must return `ErrUnsupportedTransform`.

Specification scope: validates the renderer's supported SVG 2 ClipPath transform implementation and its deterministic rejection policy; it is not an SVG 1.1 ClipPath transform requirement.

Status: **Authored — unverified**; local Go execution remains pending.

Next L1272: audit nested clip-path references and clip-rule inheritance against SVG 1.1 §14.3.2 and the clause ledger.


## L1272 — clip-rule inheritance through nested ClipPath containers (2026-12-18)

Inventory review found existing coverage for direct evenodd geometry, inheritance from `defs`, nested clip-path intersection, and cyclic self-reference. Added `TestClipPathClipRuleInheritsThroughNestedGroups` to cover the distinct case where `clip-rule="evenodd"` is declared on the `clipPath` resource itself and must inherit through multiple nested `g` elements to a compound path. The test checks the painted ring, transparent hole, and transparent exterior.

Specification area: SVG 1.1 §14.3.2 ClipPath child geometry and inherited clipping rule behavior.

Status: **Authored — unverified**; local Go execution remains pending.

Next L1273: verify per-descendant clip-rule override versus inherited rule on a sibling geometry.


## L1273 — descendant clip-rule override and sibling isolation (2026-12-18)

Added `TestClipPathDescendantClipRuleOverrideIsIsolatedFromSibling` to `clip_test.go`. The ClipPath resource supplies inherited `evenodd`; one compound path retains the hole while a translated sibling explicitly overrides to `nonzero` and fills its center. Pixel probes verify the override is local and does not mutate the sibling's inherited rule.

Specification area: SVG 1.1 §14.3.2 clipping geometry and inherited `clip-rule`.

Status: **Authored — unverified**; local Go execution remains pending.

Next L1274: test a nested group-level clip-path intersecting the outer ClipPath geometry across its descendants.


## L1274 — nested group clip-path inside a ClipPath subtree (2026-12-18)

Added `TestNestedGroupClipPathIntersectsOuterClipPathSubtree` to `clip_test.go`. The outer ClipPath contains a group with its own inner `clip-path`; the target must be clipped to the intersection of the inner group clip and outer ClipPath geometry. Four exterior probes cover left, right, top, and bottom boundaries.

Specification area: SVG 1.1 §14.3.2 nested clipping geometry.

Status: **Authored — unverified**; local Go execution remains pending.

Next L1275: audit `<use>` inside ClipPath geometry for clip-rule inheritance/override and instance-local nested clipping.


## L1275 — clip-rule inheritance through use instances (2026-12-18)

Added `TestClipPathUseInheritsAndOverridesClipRulePerInstance` to `clip_test.go`. A ClipPath contains two `<use>` instances referencing the same compound path. One inherits `evenodd` from the ClipPath and retains its hole; the other explicitly overrides to `nonzero` and fills its center. Exterior probes verify the instances do not expand beyond their geometry.

Specification area: SVG 1.1 §14.3.2 ClipPath child graphics, referenced content, and inherited clipping rule.

Status: **Authored — unverified**; local Go execution remains pending.

Next L1276: audit remaining ClipPath child element categories and distinguish supported-but-untested behavior from intentionally unsupported content.


## L1276 — ClipPath text child capability gap (2026-12-18)

Renderer audit found that `renderNode` explicitly returns `ErrUnsupportedElement` for `text`; this also applies when text is a child of a ClipPath resource. SVG 1.1 §14.3.2 allows graphics elements, including text, as clipping geometry, so this is an implementation gap rather than a missing regression alone.

Added `TestClipPathTextChildReportsUnsupportedElement` to `clip_test.go` to lock down deterministic explicit failure. This is **unsupported-behavior evidence**, not passing conformance coverage.

Status: **Authored — unverified**; local Go execution remains pending.

Next L1277: verify image and foreignObject ClipPath child alpha geometry; L1278: audit nested svg viewport and switch children.


## L1277 — embedded image as ClipPath child geometry (2026-12-18)

Added `TestClipPathEmbeddedImageUsesImageAlphaAsGeometry` to `clip_test.go`. The fixture uses the existing deterministic embedded PNG helper, clips a green target with the image, and checks interior plus all four exterior edges. The renderer's image dispatch uses `drawSVGImage`, so embedded raster alpha is available as mask geometry. External image URLs remain explicitly unsupported and are not implied by this test.

Status: **Authored — unverified**; local Go execution remains pending.

Next L1278: audit `foreignObject` as ClipPath child geometry and verify whether its HTML alpha is rendered into the clip mask.


## L1278 — foreignObject child in ClipPath (2026-12-18)

The foreign-content pipeline supports bounded XHTML parsing and layout-tree construction, but positive-size `foreignObject` painting is explicitly rejected with `ErrUnsupportedElement`. Added `TestClipPathForeignObjectChildReportsUnsupportedElement` to ensure ClipPath references report this limitation instead of silently producing empty geometry.

This is an **unsupported capability**, not implemented SVG 1.1 conformance coverage.

Status: **Authored — unverified**; local Go execution remains pending.

Next L1279: audit nested `svg` children for viewport/viewBox and overflow clipping behavior inside ClipPath resources.


## L1279 — nested SVG viewport and viewBox audit inside ClipPath (2026-12-18)

Reviewed the existing grouped regressions in `clip_test.go` rather than creating duplicate test files. L1225-L1240 already cover nested SVG viewport composition, viewBox and preserveAspectRatio mappings, overflow inheritance/overrides, percentage dimensions and origins, degenerate viewports, shared ClipPath consumers, and viewport/reference cleanup after failures and retries.

This entry records an inventory audit only. The existing tests remain **Authored — unverified** until local Go execution and independent-renderer comparison are completed.

Next L1280: inspect `switch` conditional-processing traversal when used as ClipPath child content, then add a focused grouped regression or record the precise unsupported behavior.


## L1280 — switch child in ClipPath (2026-12-18)

Added `TestClipPathSwitchChildReportsUnsupportedElement` to `clip_test.go`. The test ensures a `switch` container inside a referenced ClipPath returns `ErrUnsupportedElement` instead of silently producing an empty mask. This is explicit unsupported-behavior evidence; conditional child selection via `requiredFeatures`, `requiredExtensions`, and `systemLanguage` is not counted as implemented coverage.

Status: **Authored — unverified**; focused local Go execution remains pending.

Next L1281: implement bounded SVG `switch` conditional child selection and grouped regression coverage, with deterministic handling for unsupported conditions.


## L1281 — switch conditional child selection (2026-12-18)

Implemented the `requiredFeatures` predicate in `conditionalProcessingMatches`. Since the renderer does not advertise complete SVG feature groups, all non-empty feature requirements are conservatively rejected; `requiredExtensions` likewise remains unsupported until an extension URI is genuinely implemented. `systemLanguage` uses the existing `Options.Languages` preference list. The existing switch traversal selects the first eligible child.

Grouped regressions in `clip_test.go` now cover language fallback, unsupported-feature fallback, no eligible child (empty clip), and first matching language. The prior L1280 test that incorrectly expected every switch child to error has been replaced.

Status: **Authored — unverified**; local Go test execution remains outstanding. Do not count conditional feature-group support as implemented.

Next L1282: audit `use` shadow-tree conditional processing and nested `switch` behavior.


L1281 addendum: the `use` shadow-tree root clone now removes `requiredFeatures` as well as `requiredExtensions` and `systemLanguage`, preserving the SVG 2 exception for successful references to a conditionally tested target root. Descendant elements continue to be checked. Regression: `use_test.go`, `TestUseReferenceIgnoresTargetRootRequiredFeatures`. Authored — unverified.


## L1282 — conditional processing below referenced use roots (2026-12-18)

Added `TestUseShadowTreeNestedSwitchKeepsDescendantConditionalProcessing` to the existing `use_test.go` suite. It covers an unsupported `requiredFeatures` predicate on a descendant switch child, fallback to the next eligible child, and translated use-instance geometry. The target-root exception does not disable descendant checks.

Status: **Authored — unverified**; local Go execution remains outstanding.

Next L1283: nested switch-in-switch selection and language preference behavior across nested use instances.


## L1283 — systemLanguage prefix direction and nested switch (2026-12-18)

Corrected the matching direction: a user-preferred language tag must equal or be a hyphen-delimited prefix of a tag in `systemLanguage` (for example, preferred `en-US` matches `systemLanguage="en"`). This follows SVG 1.1 §5.8.5 and SVG 2. Added regression coverage for that direction and nested switch-in-switch selection to `TestClipPathSwitchSelectsFirstEligibleChild` in `clip_test.go`.

Status: **Authored — unverified**. Next L1284: audit empty/malformed conditional attributes and token handling.


## L1284 — conditional value boundary audit (2026-12-18)

Normative recheck corrected the L1283 prefix direction. SVG 1.1 §5.8.5 says a user-preferred language must equal a listed `systemLanguage` tag or equal a hyphen-delimited prefix of that listed tag. Preference `en` matches `systemLanguage="en-US"`; preference `en-US` does not match `systemLanguage="en"`. The implementation and integration tests now use this direction.

Added grouped direct tests for exact/multiple language tags, empty/malformed tags, invalid/no preferences, and all-of, empty, and partial token-list behavior for `requiredFeatures` and `requiredExtensions`.

Status: **Authored — unverified**. The L1283 opposite-direction statement is superseded. Next L1285: audit applicability and referenced resource-root exceptions.


## L1285 — conditional attributes on referenced resource roots (2026-12-18)

Added coverage for SVG 1.1 §5.8.6: conditional attributes on the referenced `clipPath` resource root do not disable the referencing paint operation, and the existing `use` target-root test now includes all three test attributes (`requiredFeatures`, `requiredExtensions`, `systemLanguage`) under the clearer name `TestUseReferenceIgnoresTargetRootConditionalAttributes`. Child geometry remains independently subject to rendering checks.

Regression locations: `clip_test.go`, `TestClipPathConditionalAttributesDoNotDisableReference`; `use_test.go`, `TestUseReferenceIgnoresTargetRootConditionalAttributes`.

Status: **Authored — unverified**. Next L1286: audit mask, pattern, and gradient resource-root applicability.


## L1286 — conditional attributes on Mask, Pattern, and Gradient resource roots (2026-12-18)

Audited the remaining paint-server resource roots named by L1285. Conditional-processing attributes on a referenced `mask`, `pattern`, `linearGradient`, or `radialGradient` root must not suppress the referencing graphics element. This is distinct from ordinary conditional processing on rendered descendant graphics.

Added grouped regressions to the existing module test files:
- `mask_test.go`, `TestMaskConditionalAttributesDoNotDisableReference`: all three test attributes are placed on the Mask root; an ineligible full-size child is skipped while a valid half-width child still defines the visible mask region.
- `pattern_test.go`, `TestPatternConditionalAttributesDoNotDisableReference`: all three attributes are placed on the Pattern root; an ineligible full-tile child is skipped while the eligible half-tile child paints and repeats.
- `gradient_test.go`, `TestGradientConditionalAttributesDoNotDisableReference`: all three attributes are placed on the linearGradient root; its stop list still produces the expected red-to-blue paint.

The implementation paths already treat these nodes as referenced resources rather than rendered graphics roots: Mask and Pattern descendants pass through `renderNode`, so their own conditional tests remain active; gradient stops are consumed by the paint-server parser. No production-code change was justified by this audit.

Status: **Authored — unverified**; local Go execution and independent browser/WPT comparison remain pending. These tests must not be counted as verified coverage until executed.

Next L1287: audit conditional-processing applicability for the remaining referenced rendering resources, especially `marker` and `filter` roots, and distinguish root-resource behavior from conditional processing of their rendered descendants.


L1286 addendum: the shared gradient-root applicability check is now exercised for both gradient kinds. Added `TestRadialGradientConditionalAttributesDoNotDisableReference` to the existing `gradient_test.go` suite, checking the radial center and outer edge with all three conditional attributes on the referenced root. This remains **Authored — unverified** pending local execution and reference comparison.


## L1287 — conditional attributes on Marker and Filter resource roots (2026-12-18)

Extended the referenced-resource-root audit to the remaining rendered resources named in the L1286 follow-up.

- Added `TestMarkerConditionalAttributesDoNotDisableReference` to `marker_test.go`. The Marker root carries all three conditional-processing attributes; its marker instance still paints, while an ineligible child path is skipped and an eligible child rectangle remains visible. The marker child traversal calls `renderNode`, preserving descendant conditional processing.
- Added `TestFilterConditionalAttributesDoNotDisableReference` to `filter_test.go`. A Filter root carrying all three attributes still applies its `feOffset` effect to the referencing graphics element.
- Source audit: `renderMarkers` treats the Marker as a resource root and dispatches rendered children through `renderNode`. `applySVGFilter` consumes Filter primitives directly; the Filter root itself is not passed through ordinary render-tree conditional processing.

Important remaining gap: Filter primitive descendants are currently preflighted and executed from `filter.children` without an explicit `conditionalProcessingMatches` selection step. The root test above does not establish primitive-level conditional processing. This must be handled separately rather than inferred from the Filter root exception.

Status: **Authored — unverified**; local Go execution and independent browser/WPT comparison remain pending.

Next L1288: determine the normative conditional-processing behavior for individual Filter primitives and structured descendants (`feMergeNode`, lighting children, and component-transfer functions); implement only the supported static semantics and add grouped regressions in `filter_test.go`.


## L1288 — conditional processing on Filter primitives (2026-12-18)

Implemented conditional selection for top-level SVG Filter primitives in `applySVGFilter`.

- The referenced `filter` resource root remains exempt from ordinary render-tree conditional rejection.
- Before filter validation, dependency analysis, and execution, the renderer creates a shallow Filter view containing only eligible primitives. Primitive eligibility uses the shared `conditionalProcessingMatches` implementation and the render's preferred-language list.
- The original parsed resource node is not mutated; validation, graph analysis, and execution all consume the same filtered child sequence.
- Added `feDropShadow` to the shared Filter primitive element classification so it receives the same conditional-processing treatment as the other supported primitives.
- Added `TestSVGFilterConditionalPrimitiveIsSkipped` to `filter_test.go`. An ineligible first offset primitive carries all three test attributes; the following eligible offset must use the default input and produce the expected translated output.

Status: **Implemented — unverified**; focused Go execution, full test suite, vet/race checks, and independent Filter Effects reference comparison remain pending.

Next L1289: audit conditional processing on structured Filter descendants, especially `feMergeNode`, `feFuncR/G/B/A`, and lighting source children; define each child's omission semantics before changing specialized parsers.


## L1289 — conditional processing on structured Filter descendants (2026-12-18)

Implemented conditional selection for feMergeNode, feFuncR/G/B/A, and feDistantLight/fePointLight/feSpotLight children of their corresponding structured Filter primitives. The same preferred-language context and conditionalProcessingMatches predicate used for top-level Filter primitives is applied. A shallow child-filtered primitive view ensures validation, dependency planning, and execution share one eligible child sequence without mutating parsed source nodes.

Added TestSVGFilterStructuredChildrenConditionalProcessing in the existing filter_test.go, with subtests for merge-node omission, component-transfer identity fallback, and lighting-source fallback.

Status: Implemented — unverified. Local focused Go execution and independent browser/WPT comparison remain pending.

Next L1290: audit nested child content models and define empty eligible-child semantics for each structured primitive.


## L1290 — zero-child feMerge semantics (2026-12-18)

Normative source: Filter Effects Module Level 1, §9.16 (feMerge) defines its content model as any number of descriptive elements, feMergeNode, and script elements; the specification explicitly permits any number of merge-node subelements. Zero is therefore valid.

Removed the incorrect requirement for at least one feMergeNode from both preflight validation and execution. With no effective inputs, the output surface remains transparent black. This also covers the case where all child merge nodes are excluded before the Filter graph is evaluated.

Added TestSVGFilterMergeAllowsNoMergeNodes in the existing filter_test.go: explicit empty feMerge and all feMergeNode children excluded by conditional processing. Both cases require no rendering error and transparent output.

Status: Implemented — unverified; focused Go execution and browser/WPT comparison are still pending.

Next L1291: verify feComponentTransfer zero/partial function semantics and lighting primitive light-source cardinality/content-model rules. Avoid adding test files; extend filter_test.go.


## L1291 — component-transfer optional and duplicate functions (2026-12-18)

Normative source: Filter Effects Module Level 1 §9.7 states that feComponentTransfer accepts any number of channel transfer-function children; an unspecified channel is processed as identity, and the last occurrence of a duplicate channel function is used.

Audited the existing parser/executor: zero functions naturally yields identity on all channels; omitted channels retain zero-value identity behavior; repeated functions are parsed in document order and overwrite the previous function. Because conditional processing builds the active child list before parsing, an ineligible later duplicate is omitted and the last eligible occurrence takes effect. No implementation change was needed for these semantics.

Added TestSVGFilterComponentTransferOptionalAndDuplicateFunctions to filter_test.go, covering empty functions, partial functions, duplicate functions, and an ineligible later duplicate.

Lighting cardinality was also reviewed: the parser requires exactly one effective light source and rejects multiple sources. This constraint remains after conditional child filtering; an ineligible source does not count toward the required content model.

Status: Implemented — unverified; focused Go tests and independent browser/WPT comparison remain outstanding.

Next L1292: audit descriptive children, animation/set descendants, and structured-child ordering/cardinality edge cases.


## L1292 — structured Filter descriptive and animation descendants (2026-12-18)

Audited the content-model boundaries for feMerge/feMergeNode, feComponentTransfer/feFunc*, and lighting primitives/light-source elements. Descriptive title, desc, and metadata content is inert; metadata may carry arbitrary nested XML. Applicable animation descendants animate and set are accepted for the static renderer but do not change rendered pixels. Unknown nested elements remain errors rather than being silently ignored.

Added two grouped tests to filter_test.go:
- TestSVGFilterStructuredDescriptiveAndAnimationChildrenAreInert compares output against equivalent static references for merge, component-transfer, and lighting structures, including nested metadata and animate/set descendants.
- TestSVGFilterStructuredChildrenRejectUnknownNestedElements checks rejection of unsupported nested elements in feMergeNode, feFuncR, and fePointLight.

No production-code change was required by this audit.

Status: Implemented — unverified; focused Go tests and independent browser/WPT comparison remain outstanding.

Next L1293: audit script descendants and namespace-sensitive foreign content in Filter descriptive/animation positions.


## L1293 — script content and namespace-sensitive Filter children (2026-12-18)

Normative review found lighting primitives allow direct script children, while parseSVGFilterLighting previously rejected them. Updated filter_lighting_parse.go to accept direct script elements as inert content; no script is executed. Added TestSVGFilterPrimitiveDirectScriptChildrenAreInert for feMerge, feComponentTransfer, feDiffuseLighting, and feSpecularLighting.

Added TestSVGFilterStructuredScriptChildrenAreInert for nested script children in feMergeNode, feFuncR, and light-source elements. Added TestSVGFilterForeignNamespaceChildrenDoNotAliasSVGElements to verify foreign elements with colliding local names are rejected in SVG instruction positions, and TestSVGFilterMetadataPreservesForeignFilterLikeDescendantsAsInertData to verify arbitrary foreign XML remains inert inside metadata.

Status: Implemented — unverified. CI run currently fails at package import resolution (cmd/svg2image imports github.com/jilieryuyi/svg2image); focused tests have not been executed successfully.

Next L1294: audit script/animation content models across all remaining supported Filter primitives, including feImage's animateTransform exception, and consolidate validation where safe.


## L1299 — remaining Filter primitive child content models (2026-12-18)

Normative source: Filter Effects Module Level 1 §§9.5–9.21. The simple primitive content models permit any number of descriptive elements, animate, script, and set in any order. feImage additionally permits animateTransform. The structured parent models are distinct: feMerge permits descriptive elements, feMergeNode, and script; feComponentTransfer and the lighting primitives permit their respective structured children plus descriptive/script content. Nested feMergeNode, feFunc*, and light-source elements retain their own narrower model.

Source audit confirmed the current preflight and specialized parsers already enforce these differences, including before empty-region early returns. Added grouped tests to the existing filter_test.go:
- TestSVGFilterSimplePrimitiveContentModels: inert-child pixel equivalence across every supported simple Filter primitive, including the feImage animateTransform exception.
- TestSVGFilterSimplePrimitivesRejectUnsupportedChildren: rejects animateMotion and unsupported child element types across the simple primitive set.
- TestSVGFilterStructuredParentsRejectDirectAnimationChildren: rejects direct animate/set children on feMerge, feComponentTransfer, feDiffuseLighting, and feSpecularLighting.

No production behavior change was required. Status: Authored — unverified; no local Go test result or independent renderer acceptance is claimed.

Next L1300: audit namespace-expanded names for ordinary simple-primitive child positions, ensuring foreign elements cannot alias SVG descriptive/script/animation elements while foreign XML nested within SVG metadata remains inert.


## L1300 — namespace identity in simple Filter primitive children (2026-12-18)

Audited ordinary simple-primitive child validation against expanded XML names. Foreign-namespace title, script, animate, and set elements are not SVG Filter children and must be rejected, including default-namespace foreign elements. Existing parser naming and the shared preflight validator already enforce this boundary.

Added grouped tests to the existing filter_test.go:
- TestSVGFilterSimplePrimitiveChildrenRejectForeignNamespaces: checks foreign child collisions across feFlood, feGaussianBlur, feOffset, and feImage.
- TestSVGFilterSimplePrimitiveMetadataKeepsForeignXMLInert: checks that arbitrary foreign XML nested inside SVG metadata remains opaque and does not change rendered pixels.

No production change was required. Status: Authored — unverified; local Go execution and independent renderer comparison remain outstanding.

Next L1301: compare SVG 1.1 DTD and Filter Effects Level 1 content models for descriptive children, ordering, and cardinality at Filter roots, primitive parents, and nested structured-child positions; document intentional static-renderer deviations.


## L1301 — Filter resource-root content model (2026-12-18)

Normative comparison: SVG 1.1 §15.3 permits any number of descriptive elements, Filter primitives, animate, and set at the filter root. Filter Effects Module Level 1 §7 additionally lists script. The implementation adopts the Level 1 list; embedded scripts remain inert and are never executed by this static renderer.

Found and fixed an implementation gap in applySVGFilter: root-level animate, set, and script nodes were retained in the active filter child list and later rejected as unsupported primitives. Active-filter construction now accepts and excludes these non-primitive nodes from the primitive execution graph. Descriptive nodes are likewise excluded there. Unsupported direct children (for example feMergeNode) remain rejected by primitive validation.

Added grouped tests in filter_test.go:
- TestSVGFilterRootAnimationAndScriptChildrenAreInert checks animate/set/script/descriptive children in different positions and compares rendered pixels to a static reference.
- TestSVGFilterRootRejectsUnsupportedDirectChildren ensures nested-only feMergeNode cannot appear directly under filter.

Status: implementation and tests committed, execution unverified. Next L1302: audit conditional processing and resource/dependency behavior for Filter root non-primitive children and child ordering.


## L1302 — conditional Filter graph and root-child ordering (2026-12-18)

Reviewed SVG 2 conditional processing and Filter Effects Level 1 §9.3 primitive-tree semantics against applySVGFilter. The Filter resource root remains referenceable regardless of its own conditional-processing attributes (existing regression: TestFilterConditionalAttributesDoNotDisableReference). Primitive children are filtered independently before dependency planning/execution, and structured descendants are filtered in their allowed positions. Root descriptive/animate/script/set children are removed from the static primitive graph without changing the relative order of eligible primitives.

Added TestSVGFilterRootInertChildrenPreservePrimitiveGraph to filter_test.go. It verifies pixel equivalence when root-level animate/script/set elements are interleaved between named-result primitives, and when a conditionally excluded primitive's result name is later referenced (the excluded primitive does not enter the active graph).

No production change required. Status: authored and committed, test execution unverified. Next L1303: audit disconnected primitive trees, primary-tree selection, and empty/no-tree behavior against Filter Effects Level 1 §9.3.


## L1303 — Filter with no effective primitive tree (2026-12-18)

Normative source: Filter Effects Module Level 1 §9.3. A Filter can contain multiple primitive trees; the tree whose subsequent primitive is the final primitive child is primary and contributes to the filter process. Other disconnected trees may be ignored. If no primitive tree exists, the target element is not rendered.

Found and fixed a pass-through bug in applySVGFilter: with no effective primitive, the initialized SourceGraphic remained current and was composited unchanged. This incorrectly rendered the target for an empty Filter, a Filter whose primitives were all excluded by conditional processing, and a Filter whose primitives all had display:none.

The fix checks for an effective primitive after structural preflight and image-reference cycle validation, but before filter-region allocation and execution. This ordering ensures unsupported direct children still fail validation. Added TestSVGFilterWithoutEffectivePrimitiveTreeDoesNotRenderTarget to filter_test.go, covering empty, descriptive/inert-only, conditionally excluded, and display:none-only cases.

Status: implementation and tests committed; execution unverified. Next L1304: audit disconnected primitive trees and primary-tree dependencies, including error/resource behavior of non-primary trees.


## L1304 — Filter primary primitive tree and disconnected trees (2026-12-18)

Normative source: Filter Effects Module Level 1 §9.3. A Filter may contain multiple disconnected primitive trees; the tree containing the last effective primitive is primary. Other trees may be ignored.

Added svgFilterPrimaryPrimitiveIndices in filter.go. It resolves the existing dependency plan and walks backwards from the last effective primitive, including named-result, implicit-current, and multi-input edges. applySVGFilter now evaluates only reachable primary-tree primitives. filterNeedsSourceGraphic likewise considers only the primary tree, avoiding SourceGraphic allocation caused solely by disconnected non-primary work.

Grouped regressions in filter_test.go:
- TestSVGFilterPrimaryPrimitiveTreeSelectsOnlyReachableDependencies
- TestSVGFilterDoesNotEvaluateDisconnectedNonPrimaryTree

The render regression verifies that an invalid blur parameter in a disconnected non-primary tree does not prevent the primary tree from rendering identically to a primary-only reference.

Scope limitation: structural preflight and image-reference-cycle validation still inspect the full active Filter child list. This update does not claim that all malformed non-primary content or resource references are ignored.

Status: implementation and tests committed — execution unverified. Focused Go tests and independent browser/WPT comparison remain outstanding.

Next L1305: audit non-primary tree behavior in structural preflight, feImage cycle validation, region/resource accounting, and error propagation; preserve document content-model validation while avoiding evaluation-only failures from trees that do not contribute to the primary output.


## L1305 — Non-primary Filter preflight and feImage cycle isolation (2026-12-18)

Semantic parameter preflight is now gated by primary-tree reachability. The outer pass still rejects unsupported direct filter children and invalid direct child content for simple primitives. Structured containers retain conservative nested validation even when disconnected. This is deliberate: content-model validation must not be silently dropped merely because a tree does not contribute pixels.

feImage cycle validation now scans a shallow Filter view containing only primary-tree primitives. The empty-region decode path also limits full feImage payload decoding to primary-tree feImage nodes. Added TestSVGFilterIgnoresDisconnectedFeImageReferenceCycle to filter_test.go; the existing disconnected invalid-blur render regression now also exercises semantic preflight isolation.

Known remaining edge: nested structure validation for non-primary structured primitives is still performed and may expose errors from a disconnected tree. This requires a separate content-model versus evaluation-semantics audit before changing behavior.

Status: implementation and tests committed; execution unverified. Next L1306: review structured primitive child validation and resource handling, especially feMerge, feComponentTransfer, feDiffuseLighting, and feSpecularLighting, then add compact grouped regression cases.


## L1306 — Structured non-primary Filter validation boundary (2026-12-18)

Added structure-only validators for disconnected feComponentTransfer and lighting primitives. feComponentTransfer checks allowed feFuncR/G/B/A children and permitted inert descendants but does not parse transfer-function types or numeric values when disconnected. feDiffuseLighting/feSpecularLighting checks the light-source child model (exactly one supported source, with allowed inert descendants) but skips lighting numeric/style parsing when disconnected. feMerge continues nested child validation and its bounded node count while skipping color-interpolation evaluation for disconnected trees.

Added two grouped regression tests in filter_test.go:
- TestSVGFilterSkipsSemanticPreflightForDisconnectedStructuredTrees
- TestSVGFilterStillValidatesDisconnectedStructuredTreeContentModels

The tests distinguish evaluation-only invalid values (ignored for disconnected trees) from invalid nested content models (still rejected).

Status: implementation and tests committed; execution unverified. Next L1307: inspect dependency planning, primitive region parsing, computed style traversal, and resource-budget accounting for any remaining observable work caused by disconnected trees.


## L1307 — Disconnected Filter region and resource isolation (2026-12-18)

Audited dependency planning, primitive-region calculation, and resource decoding. svgFilterDependencyPlan performs graph-only input/result resolution; it does not parse primitive-specific numeric parameters or allocate image surfaces. svgFilterPrimitiveRegion is invoked during primary primitive execution, so disconnected primitives do not trigger primitive-region parsing or target geometry work. feImage resource decoding and raster rendering are likewise restricted to primary primitives, including the empty-filter-region validation path.

Added TestSVGFilterSkipsRegionAndResourceWorkForDisconnectedTrees in filter_test.go. It covers invalid primitive x/y/width/height values, invalid feTurbulence parameters, and a malformed embedded raster data URI in disconnected trees; none should prevent the final primary feFlood from rendering.

Required graph discovery still scans input/result names and active/display state; this is retained because it determines the actual primary dependency graph.

Status: audit and test committed; execution unverified. Next L1308: verify primitive-index stability when display:none and conditional-processing remove nodes, including disconnected components, forward/unresolved result names, and feMerge input slots.


## L1308 — Primary Filter graph index stability (2026-12-18)

Added `TestSVGFilterPrimaryGraphIndicesRemainStableAfterInactiveNodes` to the existing `filter_test.go`. The pixel-equivalence fixture inserts disconnected producer/consumer components, a `display:none` primitive, and a conditionally excluded primitive before the primary tree. The primary tree combines a forward result reference, an unresolved result name, named-result dependencies, and three ordered `feMergeNode` input slots. Its output must remain byte-identical to the same primary tree without the inserted nodes.

This locks down the invariant that dependency indices are assigned over the effective primitive sequence, while merge input slots retain their individual dependency edges. No production change was justified by the source audit: `svgFilterDependencyPlan` and `svgFilterPrimaryPrimitiveIndices` both use the same filtered primitive ordering.

Status: regression authored and committed — execution unverified. Focused Go tests, full `go test ./...`, `go vet ./...`, and independent browser/WPT comparison remain outstanding.

Next L1309: inspect duplicate `result` names, repeated references to one producer across merge slots, and graph reachability when the same primitive is reachable through both implicit-current and named-result edges. Keep all cases in `filter_test.go`.


## L1309 — Duplicate Filter results and overlapping dependency edges (2026-12-18)

Audited duplicate `result` names and repeated/overlapping input edges. Runtime lookup stores each produced result under its name as primitives execute, so a later preceding producer replaces an earlier producer with the same name; forward and unresolved references fall back to the immediately preceding result. The dependency planner mirrors these rules.

Added `TestSVGFilterDependencyPlanDuplicateResultsAndOverlappingInputs` to the existing `filter_test.go`. It asserts that:
- a duplicate result name resolves to the closest preceding producer;
- an explicit named input and a missing secondary input can point to the same preceding primitive;
- repeated `feMergeNode` references remain distinct dependency edges rather than being collapsed;
- a missing merge input falls back to the immediately preceding primitive;
- primary-tree reachability includes the transitive producers without losing shared dependencies.

No production change was indicated: the planner and runtime lookup agree on the tested resolution rules, and reachability is set-based while dependency edges retain their individual input slots.

Status: regression authored and committed — execution unverified. Focused Go tests, full `go test ./...`, `go vet ./...`, and independent browser/WPT comparison remain outstanding.

Next L1310: audit built-in input keyword precedence, result-name case sensitivity, and whitespace normalization against the normative input-name rules.


## L1310 — Filter input keywords and result-name matching (2026-12-18)

Normative reference: [Filter Effects Module Level 1 §9.2](https://www.w3.org/TR/filter-effects-1/#CommonAttributes). The six built-in input names are reserved input keywords; duplicate result names resolve to the closest preceding primitive; forward and missing result references behave as if no result were specified.

Added `TestSVGFilterDependencyPlanBuiltInNamesAndCaseSensitiveResults` to `filter_test.go`. It checks that the built-in `SourceGraphic` input takes precedence over a result with the same name, a case-mismatched result reference falls back to the immediately preceding primitive, an exact-case reference resolves to the named producer, and whitespace-only `result`/implicit `in` values follow the current implementation's normalization behavior.

No production change was made. The test records planner behavior; parser-level XML attribute normalization and the precise `<custom-ident>` validity boundary remain separate questions for L1311.

Status: regression authored and committed — execution unverified. Focused Go tests, full `go test ./...`, `go vet ./...`, and independent browser/WPT comparison remain outstanding.

Next L1311: inspect XML attribute normalization and CSS custom-ident constraints for result names; distinguish parser normalization from Filter Effects input-resolution semantics before changing production behavior.


## L1311 — Unicode CSS custom-ident preservation (2026-12-18)

Audited the XML-to-filter-name boundary against [XML 1.0 §3.3.3 attribute-value normalization](https://www.w3.org/TR/xml/#AVNormalize), [Filter Effects Level 1 §9.2](https://www.w3.org/TR/filter-effects-1/#CommonAttributes), [CSS Values and Units Level 4 §4.2](https://www.w3.org/TR/css-values-4/#custom-idents), and [CSS Syntax Level 3 name code points](https://www.w3.org/TR/css-syntax-3/#name-code-point). The parser already decodes numeric character references and preserves the resulting Unicode code points; CSS custom-ident matching is case-sensitive and does not apply Unicode normalization. NBSP is a non-ASCII name code point and is valid within an identifier; L1312 corrects the earlier omission of this positive fixture.

Added `TestSVGFilterDependencyPlanUnicodeCustomIdentNames` to the existing `filter_test.go`. It exercises non-ASCII Latin and Greek identifiers, leading underscore and hyphen forms, a dashed identifier, and composed versus decomposed accented names. Each input must resolve to the exact code-point-identical preceding result.

No production change was made: the parser and dependency planner preserve the tested valid identifier values as-is. CSS escape decoding and rejection/fallback behavior for invalid custom-ident values remain a separate conformance item.

Status: regression authored and committed — execution unverified. Focused Go tests, full `go test ./...`, `go vet ./...`, and independent browser/WPT comparison remain outstanding.

Next L1313: verify escaped identifiers and invalid-value fallback through actual rendered pixel comparisons, including escaped built-in input keywords and both primary/secondary input slots.


## L1312 — CSS custom-ident escape decoding and invalid-value fallback (2026-12-18)

Normative references: [Filter Effects Level 1 §9.2](https://www.w3.org/TR/filter-effects-1/#CommonAttributes) defines `result` as `<custom-ident>` and `in` as the six reserved input keywords or a filter-primitive reference. [CSS Values and Units Level 4 §4.2](https://www.w3.org/TR/css-values-4/#custom-idents) excludes CSS-wide keywords and `default` from `<custom-ident>`; [CSS Syntax Level 3 §§4.3.7–4.3.12](https://www.w3.org/TR/css-syntax-3/#consume-an-escaped-code-point) defines identifier escape decoding.

- Added `parseSVGFilterCustomIdent` in `filter.go`: decodes simple and 1–6 digit hexadecimal escapes, consumes the optional terminating CSS whitespace, maps zero/surrogate/out-of-range escapes to U+FFFD, preserves exact Unicode code points, and validates the CSS identifier start sequence (including escaped leading digits/punctuation).
- CSS-wide keywords (`initial`, `inherit`, `unset`, `revert`, `revert-layer`) and reserved `default` are rejected as custom identifiers. Invalid `result` is treated as absent; invalid `in`/`in2` is treated as omitted, allowing the existing normative default-input behavior.
- XML parsing normalizes `result`, `in`, and `in2` on SVG Filter primitives once, so dependency planning, rendering, and region tracking share the decoded spelling. The `in` attribute on `feMergeNode` is included as well. Reserved CSS keywords are matched ASCII-case-insensitively, not with Unicode case folding.
- Added grouped tests to the existing `filter_test.go`: CSS escape forms, escaped leading characters, malformed/forbidden values, NBSP as a valid non-ASCII name code point, decoded result/input dependency matching, and invalid-value fallback.
- Correction to L1311: CSS Syntax defines non-ASCII code points as name code points; NBSP is therefore valid within a CSS identifier (it is not one of CSS's five whitespace code points). It should not have been excluded from positive identifier fixtures.

Status: implementation and regression tests committed; execution is **unverified**. Do not claim runtime conformance until focused tests, `go test ./...`, `go vet ./...`, race checks, and independent browser/WPT comparisons run.

Next L1314: audit escaped whitespace and Unicode whitespace-like code points through the full identifier storage and lookup path; fix any trimming mismatch and keep tests grouped in `filter_test.go`.


## L1313 — rendered Filter output for escaped identifiers (2026-12-18)

- Added `TestSVGFilterCustomIdentEscapesAffectRenderedOutput` to the existing `filter_test.go`.
- Render-level assertions cover a CSS-escaped named result shared by `result` and `in`, an escaped spelling of the reserved `SourceGraphic` input keyword, invalid `in2="default"` falling back to SourceGraphic, and invalid `in="initial"` falling back to the preceding primitive result.
- The cases assert absolute center-pixel RGBA values, exercising XML parsing, identifier normalization, dependency resolution, and the filter renderer together.

Status: regression authored and committed — **unverified**. A local checkout/test attempt could not start because the environment cannot resolve `github.com`; no Go test or CI pass is claimed.

Next L1319: audit whether input fallback for secondary slots and merge nodes matches the specification's unspecified-input semantics, and add rendered checks for duplicate result names consumed by `in2` and `feMergeNode`.


## L1314 — preserve escaped whitespace in Filter identifier lookup (2026-12-18)

- Audited the full path after CSS escape decoding and found a second-order mismatch: legacy `strings.TrimSpace` calls in dependency planning, result registration, input lookup, and region tracking could erase valid escaped leading/trailing whitespace, including NBSP.
- Added `filterIdentStorageValue` at the XML normalization boundary. Identifiers containing Unicode whitespace at an edge are stored as an internal NUL-prefixed hexadecimal key, avoiding collisions with valid CSS identifiers and remaining stable through existing trimming call sites. The original CSS identifier value is decoded before this storage mapping; the key is internal to the renderer.
- Added render regressions in `filter_test.go` for a leading escaped U+0020 in a named result/reference and trailing NBSP represented by an XML character reference.

Status: implementation and tests committed — **unverified**. Local Go execution remains blocked by unavailable GitHub DNS; no test pass is claimed.

Next L1315: audit all consumers of Filter input/result names for assumptions about their internal representation, add focused checks for escaped whitespace in `in2` and `feMergeNode`, and compare rendered results with equivalent ordinary identifiers where the mapping permits.


## L1315 — audit internal Filter identifier keys across all input slots (2026-12-18)

- Audited dependency planning, primitive input collection, named-region lookup, result registration, runtime input lookup, and `feMergeNode` evaluation. The internal whitespace-bearing key is preserved by standard `strings.TrimSpace` because it begins with NUL; all maps use the same key for producer and consumer.
- Removed an invalid package-qualified function declaration (`func strings.TrimSpace`) that had been introduced during the prior iteration. The code now uses the standard library implementation; CSS-specific raw attribute trimming remains in `trimCSSWhitespace` at the parser boundary.
- Added rendered-output cases for a leading escaped space through `in2` and trailing NBSP through `feMergeNode`, in addition to the existing primary-input and named-result cases.

Status: changes committed; runtime execution remains **unverified**. Continue to distinguish source-level inspection from passing Go tests.

Next L1316: run a complete static audit of SVG Filter identifier normalization for namespace-qualified attributes, duplicate result names, empty/whitespace-only values, and references across disconnected primitive trees. Add grouped regression tests before changing behavior.


## L1316 — namespace isolation, duplicate results, and empty values (2026-12-18)

- Added render regressions confirming foreign-namespace `f:result` and `f:in` attributes do not alias unqualified SVG Filter attributes.
- Added duplicate result-name coverage: a reference resolves to the most recently produced preceding primitive with that name.
- Added whitespace-only `in` and `result` coverage: the empty effective input uses the primitive's default input and an empty result does not register a named surface.
- Existing disconnected-tree coverage already exercises that unreachable primitive trees do not participate in the selected output graph; existing namespace-child tests cover foreign-namespace child elements.

Status: tests committed, execution unverified. The code-level audit found the parser's attribute-key isolation and graph/runtime maps consistent with these expected rules.

Next L1317: compare result-name matching and input fallback against the Filter Effects normative text for duplicate names, forward references, and unresolved references, then add any missing render-level cross-checks for result-region tracking.


## L1317 — closest preceding duplicate result and region propagation (2026-12-18)

- Cross-checked the Filter Effects normative rule: when a `result` name is repeated, a reference resolves to the closest preceding primitive with that name; forward and nonexistent references are treated as an unspecified input. See https://www.w3.org/TR/filter-effects-1/#element-attrdef-filter-primitive-in.
- Added a grouped unit regression verifying that the dependency planner selects the closest preceding duplicate producer and that reverse region propagation requests pixels from that producer's declared subregion only; the shadowed earlier producer receives no dependency region.
- Existing render-level duplicate-name coverage remains in place to check actual pixel selection.

Status: committed; execution remains unverified because no Go test run has been performed in this environment.

Next L1319: audit whether input fallback for secondary slots and merge nodes matches the specification's unspecified-input semantics, and add rendered checks for duplicate result names consumed by `in2` and `feMergeNode`.


## L1319 — rendered duplicate-result resolution for secondary and merge inputs (2026-12-18)

Added `TestSVGFilterDuplicateResultsResolveForSecondaryAndMergeInputs` to the existing `filter_test.go`. The `feBlend` case consumes a duplicated result name through `in2` and checks the screen-blend pixel against the latest preceding producer. The `feMergeNode` case consumes the same duplicate-name pattern and checks the merged output pixel. Existing dependency-plan assertions continue to cover the selected producer indices for both slots.

No production change was indicated by this cross-check. The regression remains **unverified** until focused Go tests and the full test suite execute; no CI pass is claimed.

Next L1320: audit omitted, empty, invalid, forward, and unresolved fallback behavior independently for `in2` and `feMergeNode`, distinguishing their normative defaults from ordinary primary `in` behavior before changing implementation.


## L1320 — secondary filter input fallback (2026-12-18)

Added `TestSVGFilterSecondaryInputFallbackMatchesUnspecifiedInput` to the existing `filter_test.go`. It checks rendered pixels for unresolved and forward `in2` result references, plus an omitted `in2`. The first two must behave as unspecified inputs and fall back to the current preceding primitive output; the omitted attribute uses the built-in source input. Existing dependency-plan tests provide structural coverage for the corresponding slots.

The audit found the current renderer and dependency plan consistent with the tested behavior, so no production code change was made. The test is committed but **not executed**; no passing test or CI status is claimed. Normative reference: [Filter Effects Level 1 — input attribute](https://drafts.csswg.org/filter-effects-1/#element-attrdef-filter-primitive-in).

Next L1321: complete the fallback matrix for primary `in` and `feMergeNode in`, including omitted, empty, invalid, forward, and unresolved values, and cross-check input-region propagation against actual rendering.


## L1321 — primary and merge-node input fallback rendering (2026-12-18)

Added `TestSVGFilterPrimaryAndMergeInputFallbackRendering` to the existing `filter_test.go`. The grouped cases verify first-primitive omitted `in` uses SourceGraphic, subsequent omitted `in` uses the preceding primitive output, unresolved/forward primary references use that same current output, and omitted/unresolved/forward `feMergeNode in` values follow the corresponding current-input fallback. Pixel-level checks exercise the full XML-to-render path.

No production change was made because the inspected parser, dependency planner, and renderer behavior aligned for these cases. Test execution remains **unverified**; no test pass is claimed.

Next L1322: compare absent and explicitly empty attributes after XML parsing/normalization, then check invalid custom-ident inputs against runtime lookup and region propagation.


## L1322 — absent versus explicitly empty filter input attributes (2026-12-18)

Added `TestSVGFilterEmptyInputAttributesMatchOmittedAttributes` to the existing `filter_test.go`. For primary `in`, secondary `in2`, and nested `feMergeNode in`, it renders both an omitted attribute and an explicitly empty XML attribute and compares the resulting center pixel. This exercises XML parsing, input normalization, dependency planning, region inference, and rendering through the public Render path.

No production change was made. Test execution remains **unverified**; no passing test is claimed.

Next L1323: establish the normative identifier grammar for filter input references and primitive `result` names, including whitespace handling, before adding invalid-token rejection or normalization changes.


## L1323 — escaped custom-ident whitespace across filter stages (2026-12-18)

Audited the existing CSS custom-ident parser and XML-boundary normalization. Added `TestSVGFilterEscapedWhitespaceCustomIdentAcrossDependencyAndRegion` to the existing `filter_test.go`. It verifies that `layer\\ bar` and `layer\\20 bar` decode to the same identifier containing a significant internal space, and that the decoded name is preserved consistently by internal storage, dependency planning, and named input-region lookup.

No production change was made. The existing parser already handles CSS escapes and protects decoded names from legacy trimming. Test execution remains **unverified**; no pass is claimed.

Specification references: Filter Effects Level 1 (https://www.w3.org/TR/filter-effects/) defines filter primitive result names as `<custom-ident>`; CSS Values Level 4 (https://www.w3.org/TR/css-values-4/#custom-idents) defines custom identifiers, reserved CSS-wide/default keywords, and case-sensitive identity.

Next L1324: close the remaining behavioral gap by testing invalid custom-ident fallback for primary/secondary/merge-node inputs and invalid result names at runtime, not only in parser and dependency-plan assertions.


## L1324 — invalid filter custom-ident runtime fallback (2026-12-18)

Added `TestSVGFilterInvalidCustomIdentFallbackRendering` to the existing `filter_test.go`. It renders four cases: invalid primary `in`, invalid secondary `in2`, invalid `feMergeNode in`, and an invalid primitive `result` followed by an omitted primary input. Center-pixel assertions verify the actual fallback behavior and ensure an invalid result name does not interrupt the implicit previous-result chain.

The current parser discards invalid custom-ident attributes before filter planning and execution; no production change was indicated. Test execution remains **unverified**.

Next L1325: review CSS escape edge cases (including escaped reserved keywords, escaped leading characters, malformed escapes, and UTF-8 handling) and ensure only unqualified SVG filter attributes participate in normalization.


L1324 clarification: invalid `in2` syntax is discarded and therefore follows the omitted secondary-input default (SourceGraphic). This differs from a syntactically valid but unresolved named `in2` reference, which follows the renderer's unresolved-reference fallback. The test expectation explicitly preserves this distinction.


## L1325 — custom-ident escape and attribute namespace boundaries (2026-12-18)

Added `TestSVGFilterCustomIdentEscapeAndAttributeNamespaceBoundaries` to `filter_test.go`. It checks escaped reserved keywords are rejected after decoding, escaped leading characters remain valid, malformed escapes are rejected, and a namespaced `ext:in` attribute does not alias the unqualified SVG `in` attribute. The namespace case checks both the expanded-name map key and the resulting implicit dependency edge.

Implementation review found that XML attributes from unrelated namespaces are retained as `{namespaceURI}localName` keys; filter normalization only consumes unqualified attribute names. No production change was indicated. Test execution remains **unverified**.

Next L1326: verify result-name case sensitivity, escape-equivalent names, duplicate result lookup, and collisions with built-in input names across graph planning and actual rendering.


## L1326 — Filter result-name identity and lookup precedence (2026-12-18)

Added `TestSVGFilterResultNameIdentityRendering` to `filter_test.go`. Actual rendering checks that result names are case-sensitive, exact-case names resolve, CSS-escape-equivalent spellings resolve to the same producer, duplicate names select the closest preceding producer, and built-in `SourceGraphic` takes precedence over a custom result with that spelling.

Review of `svgFilterDependencyPlan`, runtime `lookup`, and named input-region lookup found consistent exact-key behavior: built-ins are resolved first, custom result keys are case-sensitive, duplicate registration overwrites in execution order, and XML normalization decodes CSS escapes before the keys reach these paths. No production change was indicated. Test execution remains **unverified**.

Next L1327: render-test escaped whitespace and non-ASCII result names and verify region propagation uses the same protected storage keys without collisions.


## L1330 — rendered collision coverage for backdrop and paint inputs (2026-12-18)

Added `TestSVGFilterBackdropAndPaintBuiltinsCannotBeShadowedByResults` to the consolidated `filter_test.go`. Public Render fixtures register a lime `feFlood` result under each reserved identifier, then consume the same identifier in a following `feOffset`. Pixel checks distinguish the correct source from the colliding named result for `BackgroundImage`, `BackgroundAlpha`, `FillPaint`, and `StrokePaint`.

Combined with L1326 (`SourceGraphic`) and L1329 (`SourceAlpha`), all six built-in input identifiers now have runtime collision regressions. L1328 covers the six exact spellings in dependency planning and named input-region resolution, and confirms case-sensitive matching.

Status: committed at `5f645172ee1c56e975df7d38534b28a024e3d3d2`; Go execution and independent-renderer comparison remain unverified. This is targeted regression coverage, not a claim of 100% SVG conformance.

Next L1331: audit built-in input availability and scope transitions (backdrop enable-background inheritance/reset, none-valued fill/stroke, and nested filter/feImage scope restoration).


## L1331 — unavailable backdrop and none paint inputs (2026-12-18)

Added `TestSVGFilterBackdropAndNonePaintInputsAreTransparentWhenUnavailable` to `filter_test.go`. It verifies `BackgroundImage` and `BackgroundAlpha` produce transparent surfaces when no backdrop is enabled, and `FillPaint`/`StrokePaint` produce transparent surfaces when the corresponding paint is `none`.

Existing coverage already exercises explicit enable-background regions, transformed/nested backdrop scope, nested feImage snapshot pinning/restoration, and inherited/currentColor/gradient/pattern paints. This entry adds the missing unavailable-input cases without duplicating those fixtures.

Status: committed at `3ad3e04b7d99f252e5e955b17d35d0bf5a819b73`; Go tests and independent-renderer comparison have not been run. Next L1332 audits parent/child enable-background scope and snapshot timing for both backdrop channels.


## L1332 — nested enable-background scope snapshots (2026-12-18)

Reviewed `computedEnableBackground` and background scope setup in `engine.go`: an omitted declaration computes to initial `accumulate`; explicit `inherit` copies the parent value; explicit `new` establishes a separate backdrop owner seeded from the ancestor's accumulated surface and the current destination.

Added `TestSVGFilterNestedEnableBackgroundScopesPreserveBackdropInputs` in `filter_test.go`. It compares rendered output for omitted, `inherit`, and nested `new` child declarations while consuming both `BackgroundImage` and `BackgroundAlpha`.

Status: committed; test execution and the asserted pixel equivalence remain unverified. Next L1333 audits nested snapshot publication timing and parent visibility of completed child contributions.


## L1333 — nested accumulate backdrop publication (2026-12-18)

Reviewed `renderNodeWithBackgroundCapture`: nested accumulate containers with backdrop-reading descendants render into a private layer and publish the completed contribution to the enclosing new-scope backdrop only after successful rendering.

Added `TestSVGFilterNestedContainerPublishesCompletedBackdropContribution` to `filter_test.go`. It compares nested-container rendering with an equivalent flattened sibling sequence. A descendant consumes `BackgroundImage`, and a later parent-level sibling consumes `BackgroundAlpha`, covering both channels and the completed-container publication boundary.

Status: committed; Go test execution and pixel equivalence remain unverified. Next L1334 tests a filter attached to the nested container itself and its visibility to later parent siblings.


## L1334 — filtered nested-container backdrop publication (2026-12-18)

Added `TestSVGFilterFilteredNestedContainerPublishesFilteredOutput` to `filter_test.go`. A filter attached directly to a nested group reads caller `BackgroundImage`, then produces transparent output. A later parent sibling consumes `BackgroundAlpha`; the assertion ensures unfiltered child `SourceGraphic` is not accidentally published into the parent backdrop.

Source review confirms container filtering occurs in `renderNode` before the completed node layer is returned to the background-capture wrapper. Status: test committed; execution and pixel assertion remain unverified. Next L1335 checks the interaction with group opacity and viewport/clip isolation.


## L1335 — group opacity and backdrop publication (2026-12-18)

Added `TestSVGFilterGroupOpacityIsAppliedBeforeBackdropPublication` to `filter_test.go`. An isolated group paints an opaque child at 0.5 group opacity; a later sibling uses `BackgroundAlpha` to mask blue paint. The expected source-over alpha is approximately 192, distinguishing post-opacity publication from an unattenuated opaque contribution.

L1334's assertion was also corrected: the prior red sibling remains visible, so the expected final pixel is not transparent. Commit `0d46eae` changes the check to the expected approximately 192-alpha blue-over-red composite.

Status: source tests and documentation committed; Go test execution and pixel expectations remain unverified. Next L1336 targets nested SVG viewport clipping and clip-path isolation.


## L1336 — nested SVG viewport clipping of backdrop contribution (2026-12-18)

Added `TestSVGFilterNestedSVGViewportClipLimitsBackdropPublication` to `filter_test.go`. A nested SVG viewport clips a child whose bounds extend outside it. The child filter reads the parent `BackgroundAlpha`; a later parent sibling probes the completed snapshot inside and outside the viewport. Outside pixels should include only the earlier half-alpha red sibling, while inside pixels should additionally include the clipped green contribution.

Status: committed test; not executed, so pixel expectations remain unverified. Next L1337 covers explicit clip-path isolation separately.


## L1337 — clip-path clipping of backdrop contribution (2026-12-18)

Added `TestSVGFilterGroupClipPathLimitsBackdropPublication` to `filter_test.go`. A filtered oversized child inside a clipped group reads the enclosing `BackgroundAlpha`; a later sibling probes the resulting parent snapshot inside and outside the clip. The outside region must retain only the preceding half-alpha red contribution, while the inside region additionally reflects the clipped green contribution.

Status: test committed; not executed, so pixel expectations remain unverified. L1338 will audit clip-path ordering for nested containers with backdrop-reading descendants.


## L1338 — nested clip-path backdrop publication (2026-12-18)

Added `TestSVGFilterNestedGroupClipPathsLimitBackdropPublication` to `filter_test.go`. Two nested clipped groups contain a descendant filtered against the enclosing `BackgroundAlpha`; a later sibling probes the published backdrop. The regression distinguishes the nested clip intersection from all clipped-out pixels and verifies that only the intersection contributes the descendant's green content.

Status: committed test; not executed, so pixel expectations remain unverified. Next L1339 audits clip-path resource reuse across multiple backdrop-reading descendants and sibling isolation.

## L1339 — shared clipPath sibling reuse (2026-12-18)

Added `TestSVGFilterClipPathReuseAcrossBackdropReadingSiblings` to `filter_test.go`. Two sibling groups at different transforms reuse the same clipPath resource; each contains a backdrop-reading descendant, and a later sibling probes the parent `BackgroundAlpha`. The expected contributing regions are the union of the two translated clip rectangles only.

Corrected the invalid escaped raw-string delimiters in the L1338 test. The Go source now uses raw-string delimiters without the accidental escape characters. Go execution and pixel expectations remain unverified.

Next L1340 checks nested clip references and confirms that active-reference stack cleanup does not suppress a later independent sibling using the same resource.

## L1340 — nested clipPath reuse and reference-scope cleanup (2026-12-18)

Added `TestSVGFilterNestedClipPathReuseAcrossBackdropSiblings` to the existing `filter_test.go`. A shared outer clipPath contains a rectangle clipped by a second clipPath; two translated groups reuse the outer resource and publish backdrop-reading descendants. The later sibling probes the enclosing background. Expected contributions are only the nested clip intersection at both transformed locations.

Review confirms that cloned clip geometry retains nested clip-path attributes and that each clip reference is entered and released in a scoped render path. Test execution and pixel expectations are not yet verified.

Next L1341: cyclic clipPath references, including a cycle reached through nested clip geometry, with fail-closed behavior and isolation of unrelated later siblings.

## L1341 — clipPath cycle termination and sibling isolation (2026-12-18)

Added `TestSVGClipPathCyclesFailClosedWithoutPoisoningSiblings` in `filter_test.go`. It checks both direct self-reference and a nested two-clipPath cycle. The cyclic target must remain transparent; two subsequent independent targets using a valid clipPath must render normally. This guards both fail-closed cycle handling and reference-stack cleanup.

Static path review indicates that repeated active references are skipped and deferred scope cleanup restores availability for later siblings. Runtime test results remain unverified.

Next L1342: cycles reached through `<use>` within clip geometry and reference-depth budget boundary behavior.

## L1342 — clipPath/use cycles and combined reference-depth boundary (2026-12-18)

Added `TestSVGClipPathUseReferenceCycleAndDepthBoundary` in `filter_test.go`: a clipPath-to-use-to-clipPath cycle must fail closed without affecting unrelated sibling paint; a chain at the inclusive shared clip/use reference limit must render; one reference beyond that limit must return `ErrDocumentTooComplex`.

Implementation review confirms clipPath and use references share the active reference-depth calculation. Tests are committed but have not been run; pixel and boundary expectations remain pending runtime verification.

Next L1343: verify objectBoundingBox clip geometry prepasses for use cycles and excessive reference depth, before raster traversal begins.

## L1343 — objectBoundingBox clip geometry prepass with use references (2026-12-18)

Added `TestSVGObjectBoundingBoxClipUseGeometryPrepass` to cover use-cycle termination during geometry measurement, sibling isolation, the exact combined clipPath/use depth limit, and rejection when geometry measurement fits but clipped raster traversal exceeds the shared reference budget.

Static review: objectBoundingBox geometry is measured before the current clipPath enters `clipStack`; raster traversal subsequently counts the clipPath and use references together. The new over-limit case verifies that the final operation still rejects the excessive combined chain. Runtime execution remains pending.

Next L1344: verify nested SVG/symbol viewport and transform parity between use-instance objectBoundingBox geometry prepasses and raster traversal.

 
## L1344 — objectBoundingBox clip use viewport instances (2026-12-18)

Added `TestSVGObjectBoundingBoxClipUseViewportInstances` to cover two independently sized/positioned instances of the same referenced definition for both `symbol` and nested `svg`. The objectBoundingBox clip must track each instance's own viewport bounds and leave pixels outside both instances transparent.

Static review found matching use-level width/height override and x/y placement handling in geometry measurement and raster traversal. This pass records the parity contract without claiming a proven implementation defect. Runtime execution remains pending.

Next L1345: cover non-zero viewBox origins, preserveAspectRatio modes, nested viewport overflow clipping, and transformed use instances.

 
## L1345 — nested viewport mapping and transformed use instances (2026-12-18)

Added `TestNestedSVGViewportMatrixNonZeroViewBoxPreserveAspectRatio` for non-zero viewBox origins across meet/slice/none and alignment, plus `TestSVGObjectBoundingBoxClipUseTransformedNonZeroViewBox` for a transformed symbol use instance under an objectBoundingBox clip, with assertions separated from antialiased edge pixels.

Static review confirms the viewport mapping computes alignment scale/offset and subtracts the viewBox origin before composing with the parent transform. No production-code defect was established. Runtime execution remains pending.

Next L1346: exercise nested viewport overflow hidden/visible clipping through objectBoundingBox clips and transformed referenced SVG instances.


## L1346 — nested SVG overflow inside objectBoundingBox clip geometry (2026-12-18)

Added `TestSVGObjectBoundingBoxClipNestedSVGOverflowParity` for default, explicit hidden, and visible overflow on a nested SVG used as objectBoundingBox clip geometry. Pixel assertions compare points inside and outside the nested viewport to ensure geometry-prepass and raster clip semantics agree.

Static review found matching viewport clipping behavior in geometry measurement and raster surface composition. Runtime execution remains pending.

Next L1347: test transformed viewport clipping, intersection with explicit `clip:rect()`, and overflow computed-value handling for CSS variables and CSS-wide keywords.


## L1347 — CSS-computed overflow in nested objectBoundingBox clip geometry (2026-12-18)

Added `TestSVGObjectBoundingBoxClipOverflowCSSComputedValues` for custom-property values `hidden`/`visible` and explicit `inherit` on nested SVG viewport overflow. Assertions compare pixels inside and outside the viewport while the nested SVG is used as clip geometry.

Runtime execution remains pending. Existing raster composition intersects physical viewport and `clip:rect()` predicates in device space; transformed intersection remains the next coverage target.

Next L1348: test transformed viewport plus `clip:rect()` intersection, including non-zero viewBox origins and rotation/skew.

## L1348 — transformed nested SVG viewport and legacy clip intersection (2026-12-18)

Added `TestNestedSVGTransformedViewportIntersectsLegacyClipRect` to `clip_test.go`. The test compares the raster from a nested SVG clipped by `clip:rect()` with equivalent explicit child geometry. Both use a non-zero viewBox origin and a composed translation/rotation, so the comparison exercises clip/viewport intersection after affine mapping rather than only testing an untransformed rectangle.

The test remains **Authored — unverified**: no Go execution, pixel-equivalence result, or independent-renderer comparison is claimed. No production behavior was changed in this increment.

Next L1349: audit the same transformed nested viewport clip intersection across presentation-attribute, inline-style, stylesheet, custom-property, and inherited computed-value sources. Reuse the existing clip regression module and avoid duplicating equivalent geometry fixtures.

## L1349 — transformed nested viewport clip CSS declaration-source parity (2026-12-18)

Added `TestNestedSVGTransformedViewportClipRectCSSCascadeParity` to `clip_test.go`. One transformed nested SVG viewport fixture is rendered with the same `clip:rect()` value supplied through the presentation attribute, inline style, stylesheet, and CSS custom-property substitution. Every output pixel is compared with the presentation-attribute baseline, covering cascade-source parity while retaining the non-zero viewBox origin and affine transform from L1348.

Explicit `inherit` is deliberately reserved for a separate follow-up: the parent clipping operation itself also clips descendant output, so comparing it directly to a child-only clip would combine two distinct coordinate-space operations and create a misleading test oracle. Evidence state: **Authored — unverified**; Go execution and independent-renderer comparison remain pending. No production defect is asserted.

Next L1350: isolate `clip:inherit` computed-value behavior with a coordinate-equivalent fixture, then cover CSS-wide `unset`/initial and malformed custom-property fallback.

## L1350 — legacy clip CSS-wide keywords and custom-property fallback (2026-12-18)

Added `TestNestedSVGTransformedViewportClipCSSWideKeywordsAndVarFallback` to `clip_test.go`. On a transformed nested SVG viewport with a non-zero viewBox origin, the test compares `clip:initial`, `clip:unset`, and an invalid `clip:var(--missing-clip)` against the unclipped (`auto`) raster; a `var()` fallback rectangle is compared against the explicit `clip:rect()` raster.

Standards correction: SVG 1.1 defines `clip` as **not inherited** (while allowing the CSS-wide `inherit` keyword). Therefore ordinary inherited-value behavior is not a conformance requirement. Explicit `inherit` remains a separate targeted case because it intentionally requests the parent's computed value and needs an SVG viewport-specific coordinate-space oracle. Evidence state: **Authored — unverified**; Go execution and independent-renderer comparison remain pending.

Next L1351: add a narrowly-scoped explicit `clip:inherit` test with parent and child SVG viewport geometry arranged to distinguish inherited computed value from the parent's own clipping operation; review whether current style resolution honors CSS-wide keywords consistently.
 
## L1351 — explicit clip:inherit computed value on nested SVG viewport (2026-12-18)

Added `TestNestedSVGClipRectExplicitInheritUsesParentComputedValue` to `clip_test.go`. A parent `g` supplies a legacy `clip:rect()` declaration without itself establishing a viewport clip surface; its nested `svg` child uses explicit `clip:inherit`. The inherited raster is compared pixel-for-pixel with the same child using the equivalent explicit rectangle, and a non-empty output assertion prevents a vacuous equality.

This isolates explicit CSS inheritance from the parent's own clipping operation and retains the nested viewport's non-zero viewBox origin and affine transform. Evidence state: **Authored — unverified**; focused/full Go tests and independent-renderer comparison remain pending.

Next L1352: verify `clip:inherit` when the parent computed value is `auto`, then exercise custom-property substitution that resolves to the CSS-wide `inherit` keyword and confirm invalid-at-computed-value fallback remains `unset` (initial `auto` for this non-inherited property).
 
## L1352 — inherited auto and CSS var() resolution for legacy clip (2026-12-18)

Added `TestNestedSVGClipCSSInheritAutoAndVarSubstitution` to `clip_test.go`. The matrix covers explicit inheritance of parent `auto`, a custom property whose inherited token stream resolves to `inherit`, a `var()` fallback that resolves to `inherit`, and an invalid-at-computed-value substitution that resolves to the non-inherited property's initial `auto`. Each case is compared pixel-for-pixel with an explicit computed-value baseline and requires visible output.

Evidence state: **Authored — unverified**. Go test execution, gofmt, and independent-renderer comparison remain pending.

Next L1353: inspect CSS-wide keyword handling for legacy `clip` against `revert` and `revert-layer` support boundaries; avoid claiming cascade-layer semantics unless the stylesheet parser models layers.
 
## L1353 — legacy clip cascade rollback keywords (2026-12-18)

Added `TestNestedSVGClipRevertAndRevertLayerCascade` to `clip_test.go`. The `revert` case verifies that an author-origin stylesheet declaration rolls back past the presentation hint to the initial `auto` value. The `revert-layer` case uses two named author layers and verifies that the higher layer rolls back to the lower layer's `clip:rect()` declaration. Both compare rendered pixels with explicit baselines and assert non-empty output.

Implementation audit: the stylesheet parser recognizes `@layer`, tracks layer order, and excludes a reverted layer when resolving `revert-layer`; the property resolver treats author-origin `revert` as no modeled lower-origin declaration. This is an implementation-path inspection, not runtime validation.

Evidence state: **Authored — unverified**. Go tests, gofmt, and independent-renderer comparison remain pending.

Next L1354: exercise `revert-layer` through inline style and presentation-hint fallback, and inspect important-layer ordering so tests match the resolver's supported cascade semantics.
 
## L1354 — inline clip revert-layer and important layer ordering (2026-12-18)

Added `TestNestedSVGClipInlineRevertLayerAndImportantLayerOrder` to `clip_test.go`. The matrix covers: inline normal `revert-layer` exposing a named normal layer; inline normal `revert-layer` retaining a presentation hint when no author stylesheet declaration remains; inline important `revert-layer` exposing a named author-important declaration; and important `revert-layer` in the first layer exposing the next layer under reversed important-layer order. Rendered output is compared pixel-for-pixel with explicit-value baselines and checked for non-empty paint.

The expected behavior follows CSS Cascade Level 5 §§6.1, 6.4.3, 7.3.5: element-attached declarations precede selector-mapped declarations at equal importance; normal and important layer order is reversed; important element-attached `revert-layer` rolls back the element-attached declaration without discarding intervening author-important stylesheet rules. Presentation hints are below author CSS and remain available after layer rollback.

Evidence state: **Authored — unverified**. Go tests, gofmt, and independent-renderer comparison remain pending.

Next L1355: audit `revert-layer` when the current layer contains multiple declarations and when `revert` / `revert-layer` are produced by `var()`, including invalid-at-computed-value behavior.
 
## L1355 — same-layer rollback and var() fallback keywords (2026-12-18)

Added `TestNestedSVGClipRevertLayerSameLayerAndVarFallback` to `clip_test.go`:
- Two matching rules in the same winning layer are both discarded by `revert-layer`, exposing the lower named layer.
- A missing custom property with fallback `revert-layer` should produce the same lower-layer result, both in a stylesheet declaration and an inline declaration.
- A missing custom property with fallback `revert` should roll back to the initial value.

Static implementation review confirms that stylesheet-level `revert-layer` excludes the entire winning layer. It also identifies a likely computed-value integration gap: `styleFor` resolves `var()` after `styleProperty` has already completed the cascade, then only handles `inherit`, `initial`, and `unset`; a fallback-produced `revert-layer` reaches the bounded `rect()/auto` parser and is not re-cascaded. The new fallback case is therefore a targeted regression test for a suspected defect, not a claimed passing test.

CSS Variables Level 1 §3 permits a fallback containing a CSS-wide keyword and specifies that a value consisting only of that keyword is determined as if it had been specified directly. CSS Cascade Level 5 defines the resulting layer rollback.

Evidence state: **Authored — unverified; suspected implementation gap recorded**. Go tests, gofmt, and independent-renderer comparison remain pending.

Next L1356: implement computed-value cascade rollback for CSS-wide keywords produced by `var()` in `clip`, preserving winning-layer identity and inline-vs-stylesheet precedence; then add a regression for a fallback-produced `revert-layer` and re-run the complete clip test group.
## L1356 — computed-value rollback after clip var() substitution (2026-12-18)

Production changes in engine.go:
- Added stylesheetWinningLayer to retain the winning stylesheet declaration's layer context after var() substitution.
- In styleFor, a substituted revert now computes clip to its initial value (auto) in this renderer's modeled origins.
- A substituted revert-layer now excludes the winning stylesheet layer, or the unlayered inline declaration context, and re-evaluates the remaining stylesheet cascade. If no author declaration remains, an applicable SVG presentation hint is retained.
- The behavior is scoped to clip; other properties are not implicitly changed.

Regression coverage is the existing TestNestedSVGClipRevertLayerSameLayerAndVarFallback in clip_test.go, including stylesheet and inline fallback cases.

Review limitation: the implementation re-resolves a lower winning declaration's variables but does not recursively re-run rollback if that lower declaration itself substitutes to another rollback keyword. This nested cascade chain remains an explicit follow-up audit item.

Evidence state: Implementation and regression authored — runtime unverified. Go tests, gofmt, and independent-renderer comparison have not been run in this environment.

CI observation for L1356: the push-triggered Go workflow (run 50218927779) failed in both Test and Vet before compiling the package because cmd/svg2image/main.go imports github.com/jilieryuyi/svg2image, which go.mod does not provide. This is the repository's existing module/import configuration issue and does not establish whether the new code or tests compile. Per the current development instruction, it is recorded but does not block protocol work.

Next L1357: audit nested rollback chains, custom-property invalid-at-computed-value semantics, and presentation-hint fallback; then validate the complete clip test group.

## Active SVG protocol coverage — L1366 update (2026-12-18)

Audited the boundary between CSS-wide keywords on custom-property declarations and keywords produced by `var()` substitution in the consuming `clip` property. Added `TestSVGClipDistinguishesCustomPropertyRollbackFromVarFallback` to the existing `clip_test.go`. The grouped cases distinguish stylesheet and inline custom-property `revert-layer`, no remaining custom-property value, invalid inline substitution computing as `unset`, and fallback-produced `revert-layer` rolling back the consuming `clip` declaration.

The test source and focused design note are present. No runtime execution has been performed, so this is authored evidence only; it must not be counted as passing conformance coverage.

## Active SVG protocol coverage — L1367 update (2026-12-18)

Added `TestSVGCustomPropertyRollbackAcrossLayersAndComputedInvalidity` to the existing `clip_test.go`. It covers consecutive normal-layer rollback, consecutive important-layer rollback with reversed important layer ordering, inheritance after all local declarations are rolled back, and a winning custom property whose unresolved nested `var()` makes it invalid at computed-value time. The invalid custom property must not expose a lower-priority declaration; the consuming `var()` fallback is used.

Static review of `cssCustomPropertyValue` shows candidate selection and `revert-layer` layer removal occur before custom-property substitution, while unresolved substitution is handled by the consuming `var()` fallback. No production change was made because no executed failure has demonstrated an implementation defect.

Evidence state: **Authored — runtime unverified**. The GitHub file connector cannot run Go tests in this session. Focused tests, full `go test ./...`, `go vet ./...`, and independent browser comparison remain pending. Related tests remain consolidated in `clip_test.go`; no new test file was created.

Next L1368: audit custom-property `revert`, `initial`, `inherit`, and `unset` with nested `var()` dependencies and inherited computed values; then verify invalid-at-computed-value behavior through additional SVG presentation properties.


## Active SVG protocol coverage — L1368 update (2026-12-18)

Static review found a semantic defect in custom-property CSS-wide keyword handling: `revert` was grouped with `inherit` and `unset`, causing it to inherit the parent value. With no user-origin custom-property declarations modeled, author-origin `revert` must reach the custom property's guaranteed-invalid initial value. Updated `cssCustomPropertyValue` accordingly; `inherit` and `unset` retain inherited-value behavior, while `initial` remains guaranteed-invalid.

Added `TestSVGCustomPropertyCSSWideKeywordInheritanceSemantics` to `clip_test.go`, grouped with the existing clip/custom-property cascade regressions. The test covers all four keywords against distinct parent values.

Evidence state: **Implementation and regression authored — runtime unverified**. No Go compiler/test execution is available through the current repository editing connection. Do not mark this clause verified until focused and full Go tests execute successfully.

Next L1369: cover inline custom-property declarations, nested inherited references, and invalid computed values across SVG presentation properties beyond `clip`.


## Active SVG protocol coverage — L1369 update (2026-12-18)

Added `TestSVGInlineCustomPropertyKeywordsAndInheritedVarReferences` to the existing `clip_test.go`. The grouped regression covers inline `revert` and `initial` as guaranteed-invalid, inline `inherit` and `unset` inheriting parent computed values, nested `var()` references to inherited custom properties, and preservation of the parent's computed value after child substitution.

No production change was made in this phase. Evidence state: **Authored — runtime unverified**; Go execution, formatting, vet, and independent browser comparison remain pending. Related tests remain in `clip_test.go`.

Next L1370: inspect CSS custom-property substitution and invalid-at-computed-value handling across SVG presentation properties beyond `clip`; add focused grouped regressions and fix only demonstrated defects.


## Active SVG protocol coverage — L1370 update (2026-12-18)

Static audit found that `styleFor` parsed `opacity`, `fill-opacity`, and `stroke-opacity` without first substituting custom properties. Updated the computed-style path to resolve `var()` and consumer fallbacks before numeric parsing. The implementation distinguishes non-inherited `opacity` from inherited `fill-opacity` and `stroke-opacity` when an invalid-at-computed-value declaration behaves as `unset`.

Added `TestSVGOpacityPropertiesResolveCustomPropertiesAtComputedValueTime` to the existing `clip_test.go`, covering direct custom-property values, consumer fallbacks, invalid values, and CSS-wide inheritance keywords.

Evidence state: **Implementation and regression authored — runtime unverified**. No Go formatting, focused/full tests, vet, or independent browser comparison has been run in this environment. Keep L1370 out of verified coverage until runtime validation.

Next L1371: audit remaining SVG presentation properties for unresolved `var()` and correct inherited/non-inherited unset semantics; separately review rollback keywords produced by substitution.


## Active SVG protocol coverage — L1371 update (2026-12-18)

Updated `styleFor` to substitute custom properties before interpreting inherited SVG presentation properties: `fill-rule`, `clip-rule`, `stroke-linecap`, `stroke-linejoin`, `stroke-miterlimit`, `stroke-dasharray`, `stroke-dashoffset`, and `visibility`. Invalid computed values now follow unset/inherit behavior for these inherited properties. Dash-offset retains the existing SVG/CSS length parser.

Added `TestSVGInheritedPresentationPropertiesResolveCustomProperties` to the existing `clip_test.go`; cases cover direct custom-property values, consumer fallbacks, and invalid computed values.

Evidence state: **Implementation and regression authored — runtime unverified**. No Go formatting, tests, vet, or browser comparison has been executed. Related cases remain grouped in `clip_test.go`.

Next L1372: audit remaining SVG style fields (`font-size`, `stroke-width`, `vector-effect`, `color-interpolation-filters`, paint properties) and distinguish substituted CSS-wide rollback keywords from invalid-at-computed-value behavior.


## Active SVG protocol coverage — L1372 update (2026-12-18)

Updated `styleFor` to resolve custom properties and consumer fallbacks before parsing `font-size`, `stroke-width`, `vector-effect`, and `color-interpolation-filters`. The implementation distinguishes inherited fields from non-inherited `vector-effect`, rejects negative stroke widths, and validates the supported filter interpolation keywords.

Added `TestSVGRemainingStylePropertiesResolveCustomProperties` to the existing `clip_test.go`, covering direct values, consumer fallbacks, invalid computed values, and CSS-wide keywords.

Evidence state: **Implementation and regression authored — runtime unverified**. No Go formatting, focused/full tests, vet, or browser comparison has been executed. Do not count L1372 as runtime-verified coverage.

Next L1373: audit paint properties (`color`, `fill`, `stroke`), invalid computed values, inherited paint state, `currentColor` dependencies, and rollback keywords created by substitution.


## Active SVG protocol coverage — L1373 update (2026-12-18)

Audited `color`, `fill`, and `stroke` after custom-property substitution. Fixed a state-integrity defect: when a substituted fill/stroke token is invalid, the inherited paint color/reference and the complete context-paint metadata are now restored together, matching invalid-at-computed-value `unset` behavior for these inherited properties. The existing color path preserves inherited `currentColor` for invalid substituted colors.

Added `TestSVGInvalidSubstitutedPaintPreservesInheritedState` and `TestSVGPaintCustomPropertyFallbackAndCurrentColor` to `clip_test.go`.

Evidence state: **Implementation and regression authored — runtime unverified**. No Go formatting, tests, vet, or browser comparison has been executed. Paint grammar and paint-server fallback coverage remain incomplete; cascade-aware substituted `revert` / `revert-layer` remains a separate open item.


## Active SVG protocol coverage — L1374 update (2026-12-18)

Audited paint-server fallback behavior after custom-property substitution. Existing parsing and resource resolution retain `url()` fallback paints for missing resources, wrong resource types, and cyclic/unusable gradients. Added integration coverage in the existing `context_paint_test.go`:
- `TestContextFillCustomPropertyPreservesMissingPaintServerFallback`
- `TestContextStrokeCustomPropertyPreservesWrongTypePaintServerFallback`

No production change was made because this audit did not establish a production defect in the existing resolver. The new cases verify the substitution-to-context-paint integration when executed.

Evidence state: **Regression authored — runtime unverified**. No Go formatting, tests, vet, or browser comparison has been run. Next L1375: implement a shared cascade-aware rollback path for `revert` and `revert-layer` produced by `var()` substitution, preserving declaration source, origin, importance, and layer semantics.


## Active SVG protocol coverage — L1375 update (2026-12-18)

Audited the cascade rollback architecture. `styleFor` has a dedicated post-substitution `revert` / `revert-layer` loop for `clip`, while most other style consumers select the winning declaration through `styleProperty` and only then substitute `var()`. This is not yet a shared rollback mechanism; do not infer general CSS-wide rollback conformance from the clip implementation.

Extended `TestNestedSVGClipRevertAndRevertLayerCascade` in `clip_test.go` with custom-property and consumer-fallback cases that produce `revert-layer` after substitution. No production refactor was made: a safe shared resolver must retain declaration source, origin, importance, layer, specificity, and source order rather than copying clip-specific branches.

Evidence state: **Regression authored — runtime unverified**. No Go formatting, tests, vet, or browser comparison has been run. Next L1376: introduce a shared cascade candidate model and post-substitution rollback resolver; migrate `clip` first, then other style consumers.


## Active SVG protocol coverage — L1376 update (2026-12-18)

Introduced a shared CSS author-declaration candidate model in `engine.go`. Candidates retain value, importance, layer identity/rank, inline-versus-stylesheet source, specificity, and source order. Both custom-property winner selection and stylesheet property selection now use the shared candidate collector and ranking comparator. This is a foundation only: `clip` still has its dedicated post-substitution rollback loop, and other properties do not yet share a generic resolver. Presentation hints and non-author origins remain outside the candidate stream.

Existing custom-property cascade and clip rollback regressions cover the migrated paths, including L1375's variable-substituted `revert-layer` cases. No new test was added for this behavior-preserving refactor. **Runtime unverified:** no Go formatter, tests, vet, or browser comparison has been run. Next L1377: build a generic post-substitution rollback resolver over the shared candidate stream, migrate `clip` first, and preserve presentation-hint fallback semantics.


## Active SVG protocol coverage — L1377 plan (2026-12-18)

L1376 introduced the shared CSS author-declaration candidate model and ranking comparator in `engine.go`. L1377 is the implementation phase for generic post-`var()` rollback, beginning with migration of `clip`. The resolver contract must preserve candidate source, importance, layer identity/rank, specificity, and source order; apply `revert` / `revert-layer` after substitution; remove the complete winning layer; correctly compare inline and stylesheet candidates during rollback; and preserve presentation-hint fallback only after author declarations are exhausted. Property-specific computed-value invalidation and inheritance remain caller-controlled. User/UA origins are not modeled and must not be implied by this work.

Planned tests remain grouped in `clip_test.go` and existing cascade/style test files. No additional test file is planned. Acceptance requires focused tests, full `go test ./...`, `go vet ./...`, gofmt, and independent renderer comparison. Remote GitHub edits alone are authored evidence, not runtime-verified conformance.

Status: **Planned — implementation not yet started.**

## Active SVG protocol coverage — L1377 implementation (2026-12-18)

Added `resolveCSSCascadeCandidates` in `engine.go` as a reusable post-substitution rollback primitive over the L1376 candidate model. It preserves the winning candidate's declaration metadata, invokes a caller-supplied substitution callback before interpreting `revert` / `revert-layer`, removes every candidate in the winning layer, and returns invalid-at-computed-value substitution as `unset` without exposing a lower declaration. Author-only origin scope is explicit; user/UA origins are not modeled.

Added three focused regressions to the existing `clip_test.go` module group for var()-produced layer rollback, metadata preservation, and invalid substitution. This is a shared resolver foundation only: `styleFor`'s legacy `clip` path has not yet been migrated, and no other style consumer uses the helper. **Runtime unverified:** gofmt, focused/full tests, vet, and browser comparison have not run.

Next L1378: migrate `clip` to the shared resolver while preserving parse-time invalid-declaration filtering, inline-versus-stylesheet ordering, property-specific CSS-wide keyword behavior, and presentation-hint fallback. Keep all related regressions in `clip_test.go`.

## Active SVG protocol coverage — L1378 implementation (2026-12-18)

Migrated SVG 1.1 `clip` computed-value resolution in `engine.go` to the shared metadata-preserving author candidate stream. Raw declarations with invalid clip syntax are filtered before cascade unless they contain `var()`; custom-property substitution then occurs on the winning candidate, before `revert` / `revert-layer` interpretation. The shared resolver now removes the complete winning author layer, including inline and stylesheet declarations in the unlayered layer. The computed clip consumer retains its property-specific handling for `inherit`, `initial`, `unset`, invalid-at-computed-value declarations, and the explicit no-user/UA-origin limitation. Presentation-attribute fallback occurs only when the author candidate stream is exhausted; author `revert` resolves to the initial value.

Added one grouped regression in the existing `clip_test.go` covering stylesheet and inline `var()`-produced `revert-layer`, invalid computed-value behavior, exhausted-layer presentation-hint fallback, and `revert` versus presentation hints. No new test file was created.

**Evidence status: authored / runtime-unverified.** GitHub file updates completed on `main`; no local Go formatter, focused tests, full `go test ./...`, `go vet ./...`, race run, or independent browser comparison was executed in this pass. Do not count this as runtime-verified conformance.

### Next L1379 plan

1. Audit the remaining `markerCascadeProperty` parallel candidate implementation for a concrete behavior mismatch with the shared candidate resolver; do not migrate mechanically.
2. If a demonstrable mismatch exists, migrate only the affected marker property path while preserving marker shorthand expansion, inheritance, and presentation-hint semantics.
3. Keep regression cases in the existing marker/style test module; do not add a new test file unless a genuinely separate subsystem requires one.
4. Run gofmt, focused tests, `go test ./...`, `go vet ./...`, race validation, and independent renderer comparison when a local Go environment is available.
5. Keep SVG coverage claims scoped to the tested property path; user and UA cascade origins remain unsupported.

## Active SVG protocol coverage — L1379 implementation (2026-12-18)

Audited `markerCascadeProperty` and confirmed it is an active path through `computedMarkerProperty`. The bespoke resolver had two semantics that a direct swap to `cssCascadeCandidates` would lose: the SVG `marker` shorthand contributes to each longhand, and XML presentation attributes are lower-priority candidates that can reappear after author `revert-layer`. The old path also substituted `var()` after its rollback loop, so a fallback such as `var(--missing, revert-layer)` was returned as a literal marker reference instead of rolling back the author layer.

Replaced the local marker candidate/ranking loop with a candidate stream built from the shared longhand and shorthand collectors plus explicit presentation-hint candidates. The shared resolver now performs custom-property substitution before interpreting rollback keywords. Marker-specific handling remains responsible for inherited `inherit`/`unset`, initial/`revert` as `none`, and the existing no-user/UA-origin scope.

Added grouped regressions to the existing `marker_test.go` for stylesheet longhand rollback, shorthand-to-longhand rollback, inline unlayered rollback, and recovery of longhand and shorthand presentation hints after author layers are exhausted. No new test file was created.

**Evidence status: authored / runtime-unverified.** No local Go formatting, focused tests, full test suite, vet, race run, or independent renderer comparison was executed. The migration preserves the existing shorthand and presentation-hint source model but must not be reported as runtime-verified.

### Next L1380 plan

1. Audit the shared resolver against the remaining CSS consumers for differences in invalid-declaration filtering and property-specific computed-value semantics.
2. Select one concrete SVG protocol mismatch before migrating another consumer; do not perform a mechanical all-properties rewrite.
3. Keep tests in the existing module test files and preserve the current no-new-file preference.
4. Run gofmt, focused tests, `go test ./...`, `go vet ./...`, race validation, and independent renderer comparison when a local Go environment is available.
5. Keep user/UA cascade origins and unimplemented CSS features explicitly out of conformance claims.

## Active SVG protocol coverage — L1380 implementation (2026-12-18)

Audited the remaining opacity-family consumers in `styleFor`. Before this change, `opacity`, `fill-opacity`, and `stroke-opacity` selected the raw cascade winner through `styleProperty`, then substituted `var()`. A fallback-produced `revert-layer` was consequently treated as an invalid numeric value instead of rolling back the winning author layer. Invalid raw numeric declarations were also not consistently discarded before candidate selection.

Added `resolveSVGOpacityCascade` in `engine.go`. It filters unsupported/invalid raw numeric values before cascade, retains values requiring `var()` substitution, adds presentation attributes as lower-priority candidates, and delegates post-substitution rollback to `resolveCSSCascadeCandidates`. Existing property-specific computed behavior remains explicit: `opacity` is non-inherited with initial value 1, while `fill-opacity` and `stroke-opacity` inherit their parent values when unset or invalid at computed-value time.

Added grouped tests to the existing `clip_test.go` for variable-produced rollback across all three properties, invalid raw declaration filtering, invalid substituted-value behavior, and presentation-hint recovery after author-layer exhaustion. No new test file was added.

**Evidence status: authored / runtime-unverified.** Local gofmt, focused tests, `go test ./...`, `go vet ./...`, race validation, and independent renderer comparison remain unexecuted because this environment has no repository checkout and cannot resolve GitHub for cloning.

### Next L1381 plan

1. Audit the inherited paint properties `fill` and `stroke` for post-substitution CSS-wide rollback, preserving paint-server references, `currentColor`, opacity, and object-bounding-box context metadata.
2. Implement only the property path(s) with a demonstrated mismatch; keep property-specific invalid-value and inheritance rules explicit.
3. Add regression coverage to existing paint/style test files rather than creating a new file.
4. Run gofmt, focused tests, `go test ./...`, `go vet ./...`, race validation, and independent renderer comparison when a local Go environment is available.
5. Do not broaden the conformance claim beyond the migrated paint properties; user/UA cascade origins remain unmodeled.

## Active SVG protocol coverage — L1381 implementation (2026-12-18)

Audited inherited SVG paint properties and confirmed `fill` and `stroke` had the same post-substitution rollback gap as the opacity family. Their prior style path selected the raw cascade winner, substituted `var()`, and then parsed the paint; a fallback-produced `revert-layer` therefore became an invalid paint instead of exposing the previous layer.

Added `resolveSVGPaintCascade` in `engine.go`. It filters invalid raw paint values before cascade, retains custom-property expressions for computed-value processing, includes the SVG `marker`-independent presentation-hint fallback as lower-priority candidates, and uses the shared resolver to apply `revert` / `revert-layer` after substitution. Paint parsing remains property-specific and continues to preserve `context-fill`, `context-stroke`, `currentColor`, paint-server references, fallback colors, and inherited paint-context metadata. `fill` initial remains black; `stroke` initial remains none; both inherited properties restore the parent's complete paint state for unset/invalid computed values.

Added grouped regression coverage in the existing `paint_test.go` for stylesheet layer rollback on fill/stroke and presentation-hint recovery after author-layer exhaustion. No new test file was created.

**Evidence status: authored / runtime-unverified.** No local gofmt, focused tests, `go test ./...`, `go vet ./...`, race validation, or independent renderer comparison was executed. The environment has Go installed but cannot clone the repository because GitHub DNS resolution is unavailable.

### Next L1382 plan

1. Audit the `color` property and paint-server context propagation for post-substitution rollback, especially `currentColor` consumers in gradients, Patterns, and markers.
2. Preserve the inherited color semantics and avoid invalidating already-computed paint references or their context metadata.
3. Migrate only a demonstrated mismatch; keep regressions in existing paint/style test files.
4. Run gofmt, focused tests, `go test ./...`, `go vet ./...`, race validation, and independent renderer comparison when local source is available.
5. Continue to mark the CSS implementation as a tested subset, not full CSS or SVG conformance.

## Active SVG protocol coverage — L1382 implementation (2026-12-18)

Audited `color` and confirmed a post-substitution rollback mismatch affecting `currentColor`: a winning `color: var(--missing, revert-layer)` was substituted only after cascade selection and then treated as an unrecognized color, retaining the inherited color rather than exposing the preceding author layer.

Added `resolveSVGColorCascade` in `engine.go`. It filters invalid raw color declarations before cascade, includes lower-priority presentation hints, substitutes custom properties on the winning candidate, and applies whole-layer rollback through the shared resolver. `styleFor` retains the inherited-property behavior: `initial` / author `revert` resolve to black, `inherit` / `unset` and invalid computed values use the parent's computed color, and `currentColor` resolves to the inherited color value. The resolved color is computed before fill/stroke paint so existing `currentColor` consumption remains ordered correctly.

Added grouped regressions to the existing `paint_test.go` for lower-layer restoration, presentation-hint recovery, currentColor consumption by fill, and invalid computed-value inheritance. No new test file was created.

**Evidence status: authored / runtime-unverified.** Local Go formatting, focused/full tests, vet, race validation, and independent renderer comparison remain unexecuted because the repository cannot be cloned in this environment.

### Next L1383 plan

1. Audit `vector-effect` and stroke-related properties for remaining CSS-wide keywords produced by `var()`, distinguishing inherited from non-inherited computed-value behavior.
2. Migrate only the property path with a concrete mismatch and preserve stroke geometry / non-scaling transform semantics.
3. Add focused tests to existing `clip_test.go` or `paint_test.go`; do not add a new file for a small property group.
4. Run gofmt, focused tests, `go test ./...`, `go vet ./...`, race validation, and independent renderer comparison when local source is available.

## Active SVG protocol coverage — L1383 implementation (2026-12-18)

Audited `vector-effect` and confirmed the non-inherited property had the same `var()`-produced `revert-layer` gap. Added `resolveSVGVectorEffectCascade` in `engine.go`, filtering unsupported raw tokens before cascade, resolving custom properties before rollback, and including SVG presentation attributes as lower-priority candidates. The computed consumer preserves the property-specific behavior: `non-scaling-stroke` enables the mode, `inherit` uses the parent value, and `none`, `initial`, `unset`, `revert`, or invalid-at-computed-value results use the non-inherited initial value.

Added grouped regressions to the existing `clip_test.go` for lower-layer restoration, invalid computed-value reset, and presentation-hint recovery after author-layer exhaustion. No new test file was created.

**Evidence status: authored / runtime-unverified.** Local gofmt, focused tests, `go test ./...`, `go vet ./...`, race validation, and independent renderer comparison remain outstanding.

### Next L1384 plan

1. Audit `stroke-width`, `stroke-dasharray`, and `stroke-dashoffset` for post-substitution rollback and invalid raw declaration filtering.
2. Preserve each property's own grammar, inherited/initial behavior, unit handling, and downstream stroke geometry.
3. Migrate only the affected property paths; keep tests in the existing stroke/paint test files.
4. Run gofmt, focused tests, `go test ./...`, `go vet ./...`, race validation, and independent renderer comparison when local source is available.


## 2026-12-18 — SVG conformance L1384 implementation checkpoint

Migrated `stroke-width`, `stroke-dasharray`, and `stroke-dashoffset` to a shared property-aware resolver that performs custom-property substitution before CSS rollback. Raw values retain distinct validation: non-negative numeric stroke width, a valid dash list or `none`, and signed numeric dash offset. Invalid raw declarations are filtered before cascade; invalid values produced by substitution compute as `unset` and inherit. The presentation attributes remain the final lower-priority candidates.

The computed-property application preserves each property's inheritance and initial behavior: stroke width resets to 1, dash array to none, and dash offset to 0 for `initial`/author `revert`; `inherit` and `unset` use the parent values. Added grouped regressions to the existing `clip_test.go` for lower-layer restoration through `var(..., revert-layer)`, invalid computed-value inheritance, presentation-hint fallback, and per-property initial values. No new test file was created.

**Validation status: authored/runtime-unverified.** GitHub Actions remains waived per the development policy. Local gofmt, focused/full tests, vet, race testing, and independent renderer comparison have not been run in this environment.

Next L1385: close the concrete SVG stroke-value grammar gaps exposed by the normative review: support `stroke-width` and `stroke-dashoffset` length-percentage values, and length-percentage entries in `stroke-dasharray`; resolve percentages against the normalized current viewport diagonal, preserve signed dash offsets versus non-negative widths/dashes, and audit `pathLength` scaling. Keep the new parsing and rendering regressions grouped in the existing stroke/style test file. After that, continue the `stroke-linecap`, `stroke-linejoin`, and `stroke-miterlimit` cascade audit.


## Active SVG protocol coverage — L1385 implementation checkpoint (2026-12-18)

Implemented viewport-relative stroke length parsing in `engine.go`. Added normalized SVG viewport diagonal calculation (`hypot(width,height)/sqrt(2)`) and used it as the percentage basis for `stroke-width`, `stroke-dasharray`, and `stroke-dashoffset`. Stroke dash lists now accept length-percentage components, including CSS math expressions with internal whitespace; signed dash offsets remain supported while stroke widths and dash components reject negative computed values. Root and nested SVG user-space viewport context is propagated through computed style.

Added grouped regressions to the existing `paint_test.go` for normalized-diagonal percentages, absolute-length mixed dash lists, `calc()`, odd dash-list repetition, negative width/dash rejection, signed negative dash offsets, and percentage behavior without an active viewport. No new test file was created.

**Validation status: authored / runtime-unverified.** Remote GitHub file updates succeeded, but local gofmt, focused tests, `go test ./...`, `go vet ./...`, race validation, and independent renderer comparison have not been executed. GitHub Actions remains non-blocking per the development policy.

Remaining L1385 work: audit `pathLength` scaling for dash distances, ensure nested viewport percentage bases are exercised by render-level tests, and check CSS relative units (`em`/`ex`/`rem`) against the correct computed font context. Then proceed to the `stroke-linecap`, `stroke-linejoin`, and `stroke-miterlimit` cascade audit.
