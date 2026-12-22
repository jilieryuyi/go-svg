## L10 — Lighting pipeline regression repair (2026-12-22)

- Consolidated render regressions in `filter_test.go`; no additional test files.
- The non-uniform-alpha end-to-end fixture now uses adjacent per-column opacity values so its height-field gradient is explicit and independent of Gradient paint behavior.
- Rotated/sheared Specular Lighting tests now assert SVG's specular output alpha (`max(R,G,B)`), while Diffuse Lighting remains opaque. This fixes incorrect test expectations without weakening region clipping assertions.
- **Status:** source/test correction committed; focused/full execution and independent-renderer comparison remain unverified. Do not mark L1-L5 accepted.
- **Next:** run focused lighting cases; inspect SourceGraphic alpha and lattice normal values if the diffuse regression remains flat, then continue light-source, affine-boundary and allocation-cleanup acceptance.

# SVG Filter Lighting Implementation Plan

## Goal and scope

Implement the SVG 1.1 static-rendering subset for `feDiffuseLighting` and `feSpecularLighting`, including their light-source children. This work is separate from Filter Background Inputs Phase C; Phase C remains open until its runtime and independent-renderer acceptance gates are met.

Normative baseline: SVG 1.1 Second Edition, Filter Effects sections 15.8 and 15.14 / 15.22. Filter Effects Level 1 may be used as a cross-check, but edition-specific behavior must be recorded rather than silently mixed.

## Current repository state

- Filter preflight accepts both lighting primitives and validates their content model and bounded numeric attributes.
- Shared alpha-height, surface-normal, and distant/point/spot light geometry helpers are implemented.
- `feDiffuseLighting` now has an initial raster execution path for all three light-source types, including transformed light coordinates, kernel-unit scaling, spot cone attenuation, linearRGB light-color handling, opaque output, and primitive-region clipping through the shared filter pipeline.
- `feSpecularLighting` now has an initial Phong-style raster path wired into the filter graph. It evaluates the half-vector highlight, spot attenuation, exponent and constant, emits premultiplied highlight pixels with alpha equal to the maximum straight-color component, and supports the three light-source types. Local Go execution and independent-renderer comparison remain outstanding.

## Design constraints

1. Treat the input alpha channel as the height/bump map; do not derive surface height from RGB.
2. Use premultiplied RGBA surfaces and the existing temporary-surface budget. Every auxiliary allocation must be released on success and every error path.
3. Honor the filter's effective color-interpolation space. The default is linearRGB; sRGB is an explicit override.
4. Keep lighting output semantics distinct:
   - diffuse lighting produces an opaque light map;
   - specular lighting produces a non-opaque highlight map whose alpha is the maximum of its output color components.
5. Apply primitive subregion clipping and named-result chaining through the existing filter graph path.
6. Reject malformed or unsupported light-source content deterministically. Do not silently substitute a different light.
7. Bound all numeric inputs and intermediate calculations; reject NaN, infinity, invalid geometry, and resource-exhausting values.

## Delivery phases

### L1 — Parsing, content model, and validation

- Accept `feDiffuseLighting` and `feSpecularLighting` in the primitive allowlist.
- Accept exactly one light source child: `feDistantLight`, `fePointLight`, or `feSpotLight`; descriptive children (`title`, `desc`, `metadata`) may appear in any order.
- Validate primitive child structure and reject duplicate/missing light sources and unknown children.
- Validate `surfaceScale`, `diffuseConstant`, `specularConstant`, `specularExponent`, `kernelUnitLength`, `lighting-color`, and light-source parameters.
- Validate spot-light target, focus, cone and limiting-angle rules, including finite values and safe ranges.
- Add empty-region validation tests so malformed lighting content cannot bypass checks.

### L2 — Shared geometry and light evaluation

- Define an internal light-source representation and parse distant, point, and spot lights.
- Implement alpha-height sampling and surface-normal construction, including edge sampling and kernel-unit scaling.
- Implement normalized light vectors and spot cone/focus attenuation.
- Add deterministic unit tests for flat surfaces, alpha steps, boundaries, light vectors, and invalid numeric values.

### L3 — Diffuse lighting

- Implement Lambertian diffuse evaluation using `diffuseConstant`, surface normals, light color, and light-source direction.
- Produce an opaque light-map surface as specified.
- Add tests for each light-source type, color-space behavior, default values, named results, primitive subregions, and transparent/opaque input alpha.

### L4 — Specular lighting

- Implement the Phong specular term using the half-vector and `specularExponent`.
- Preserve non-opaque output alpha semantics.
- Add tests for highlight shape, exponent changes, zero specular constant, each light-source type, and composition through arithmetic `feComposite`.

### L5 — Resource safety and conformance acceptance

- Add allocation-failure and retry tests, budget accounting, cleanup, and destination atomicity.
- Add fuzz/property tests for numeric parsing and degenerate geometry.
- Compare canonical fixtures against at least one independent SVG renderer; document tolerances and intentional differences.
- Run focused tests, `go test ./...`, `go vet ./...`, and race checks in a complete Go environment.
- Update the protocol inventory only after implementation and acceptance evidence exists.

## Current implementation progress (2026-12-15)

- L1 parser/content-model validation has an initial implementation: both lighting primitive names are recognized during filter preflight; exactly-one light-source structure, descriptive child handling, numeric defaults/ranges, lighting color, and kernel-unit validation are checked before filter-region execution.
- Added focused parser tests for all three light-source types and malformed structures/values. These tests have been committed but have not yet been executed in a local Go environment; L1 is therefore implemented but not accepted.
- L2 now has reusable alpha-height sampling, Sobel surface-normal generation, distant/point light direction vectors, and spot-light angular attenuation helpers. The raster paths now sample along transformed kernel vectors and convert the height gradient with the affine inverse transpose, rather than approximating non-uniform scale using independent axis magnitudes. Focused unit tests cover flat/ramp height maps, invalid samples, normalized directions, and spot cone behavior.
- The geometry helpers are now connected to the filter raster pipeline for `feDiffuseLighting`. The first diffuse renderer uses the alpha height map and supports distant, point, and spot light direction/cone evaluation. Focused source-level tests cover a flat surface, a back-facing opaque-black sample, point and spot lighting, sRGB versus linearRGB evaluation, and end-to-end filter dispatch.
- This implementation has not yet been executed locally or compared with an independent renderer. L2/L3 remain implementation-in-progress, not accepted; L4 has an initial raster implementation and focused source-level tests but is not accepted; L5 safety/conformance remains pending.

## Acceptance checklist

- [ ] L1 parser/content-model validation complete and locally verified.
- [ ] L2 shared light and normal calculations integrated and locally verified.
- [ ] L3 diffuse lighting complete and independently compared.
- [ ] L4 specular lighting complete and independently verified.
- [ ] L5 resource, fuzz, and renderer comparison complete.
- [ ] Documentation records actual supported behavior and known differences.

## Explicit non-goals

This plan does not add animation, DOM scripting, external resource fetching, or browser runtime behavior. It does not claim full SVG 2 conformance. Lighting support is not considered complete merely because the elements parse.


### L4 initial specular renderer (2026-12-15)

- Added a Phong-style half-vector highlight evaluator for distant, point, and spot light sources.
- Applied `specularConstant`, `specularExponent`, light color, spot focus/cone attenuation, transformed light coordinates, kernel-unit scaling, and effective `sRGB` / `linearRGB` conversion.
- Output is stored premultiplied; alpha is the maximum straight-color component. A zero specular constant produces transparent output.
- Connected `feSpecularLighting` to the filter primitive execution path and added focused direct-renderer and full-`Render` tests.
- These tests are committed but not run. Numerical behavior and color/alpha semantics still require independent SVG renderer comparison; L4 remains open.


### Affine lighting-normal correction (2026-12-15)

- Replaced the axis-magnitude kernel approximation in both lighting raster paths with a full affine-aware surface-normal calculation.
- Bilinearly samples the alpha height field along the two transformed user-space kernel vectors; samples outside the input bounds contribute transparent black.
- Converts the user-space height gradient to device-space using the inverse transpose of the affine linear transform. This correctly accounts for rotation, shear, non-uniform scale, and reflection; singular transforms fail deterministically.
- Added regression coverage for a sheared transform whose expected device-space normal has no Y component, singular-transform rejection, fractional bilinear samples, transparent-edge interpolation, and extreme out-of-bounds coordinates.
- This is source-level implementation only; Go execution and independent renderer comparison remain pending.


### Point/spot surface-height correction (2026-12-15)

- Both diffuse and specular renderers now construct point/spot surface positions with Z sampled from the alpha-derived height field at the pixel center.
- This removes the previous flat z=0 assumption and makes point/spot light direction and spot-cone evaluation respond to `surfaceScale`.
- Added a diffuse point-light regression with an analytically expected 3D direction. Source-level only; test execution and independent-renderer validation remain pending.


### Spotlight attenuation verification (2026-12-15)

- Spotlight follow-up: added exact limiting-cone boundary and focus-exponent unit tests, invalid target/focus rejection tests, and a diffuse raster regression proving that a zero-degree cone illuminates only the on-axis sample. Corrected the lighting parser comment to reflect its preflight and raster role. These are committed source-level regressions; runtime execution remains pending.


### Spotlight cone range correction (2026-12-15)

- Normative spot-light cone audit (SVG 1.1 §15.8.4): `limitingConeAngle` is an angle in degrees, and the spec's cone test is based on `-L·S < cos(angle)`; it does not impose the implementation's former 90-degree ceiling. The parser and geometry evaluator now accept angles through 180 degrees while still excluding the rear hemisphere. Added parser and geometry regressions for 120 degrees, updated the invalid upper-bound case to 181 degrees, and added a specular-lighting raster regression for cone clipping. The specification recommends smoothing/anti-aliasing at the cone boundary; current raster path still uses a hard threshold, so boundary smoothing remains an explicit conformance gap.


### Spotlight cone boundary antialiasing (2026-12-15)

- Spotlight cone antialiasing: both diffuse and specular raster paths now estimate per-pixel spotlight contribution on a 4×4 subpixel grid, averaging the spot focus/cone factor instead of making a single hard center-sample decision. Added geometry coverage asserting fractional illumination for a partially covered pixel and zero contribution for a fully outside pixel; updated both raster regressions to use a narrow 2-degree cone. This is a deterministic supersampling approximation, not a claim of exact analytic coverage. Runtime execution and independent-renderer comparison remain pending.


### Spotlight sampling scope correction (2026-12-15)

- Follow-up optimization/correctness guard: subpixel sampling is now limited to spotlights that actually specify `limitingConeAngle`. Without a limiting cone there is no cone edge to antialias, so the renderer preserves the original pixel-center focus evaluation and avoids 16 unnecessary light-factor evaluations per pixel. Added a regression comparing the no-cone helper result exactly against the center-sample angular factor. Runtime execution remains pending.


### Normative Sobel surface normals (2026-12-15)

- Normative surface-normal correction: replaced the renderer's central-difference gradient with the SVG 1.1 §15.14 3×3 Sobel kernels. The implementation selects the prescribed kernel and normalization factor for interior pixels, each edge, and each corner, samples the alpha height field at the transformed kernel offsets, then applies the affine inverse-transpose conversion. Both diffuse and specular renderers share this path. Added a planar alpha-ramp regression checking all nine interior/edge/corner classes against the same analytically expected normal. This remains source-level evidence until Go tests and independent-renderer comparisons run.


Lighting edge-case update (2026-12-15): added deterministic handling for 1×N and N×1 alpha height maps. The singleton axis has no measurable height slope; the remaining axis uses centered differences for interior samples and one-sided differences at its endpoints. A 1×1 height map yields a flat normal. Added analytical regressions for all three shapes. This is an implementation-defined fallback for degenerate raster dimensions; SVG 1.1's published Sobel tables describe interior, edge, and corner cases but do not separately specify singleton-width/height images. Go test execution and independent-renderer comparison remain pending.


### L5 singular-transform preflight and output atomicity (2026-12-15)

- Centralized affine lighting-transform validation and invoke it before color setup or pixel iteration in both `feDiffuseLighting` and `feSpecularLighting`.
- Singular and non-finite transforms now fail before either renderer can mutate its destination, including cases where the raster intersection would otherwise skip per-pixel normal calculation.
- Added independent destination-sentinel regressions for both lighting paths. These are source-level tests only; L5 remains open until local Go execution, full-suite/vet/race checks, and independent SVG renderer comparison are completed.


### L5 sampling-parameter preflight and error atomicity (2026-12-15)

- Added shared preflight validation for finite, non-negative `surfaceScale`, positive finite kernel units, and spotlight focus/cone/target geometry. Both diffuse and specular renderers run these checks before entering their pixel loops.
- Added four regressions (diffuse/specular × invalid surface scale/invalid spotlight exponent) that assert every destination byte remains unchanged when preflight rejects the input. This closes additional partial-write error paths beyond singular affine transforms. Runtime Go tests and reference-renderer checks remain pending.


### L5 light-coordinate and coefficient preflight (2026-12-15)

- Added shared finite-value validation for transformed point/spot light positions and primitive coefficients. Diffuse constants must be finite and non-negative; specular constants must be finite and non-negative; specular exponents must be finite and within the SVG range [1, 128].
- Both renderers reject invalid direct-call parameters before touching destination pixels, rather than relying solely on XML parsing to have sanitized them.
- Added sentinel-buffer regressions for NaN diffuse/specular constants and NaN/Inf point-light coordinates and coefficients. Runtime Go tests and reference-renderer validation remain pending.


### L5 aliased source/output safety (2026-12-15)

- Both diffuse and specular lighting renderers now snapshot the source RGBA surface before writing output. This preserves the original alpha height field when callers pass the same image as source and destination, or use overlapping subimages backed by shared pixels.
- Added in-place point-light regressions for both primitives. Each compares aliased rendering byte-for-byte against rendering from an independent source snapshot.
- The snapshot currently uses a straightforward row copy for correctness. Allocation/resource-limit policy and runtime Go test execution remain open; this change does not close L5.


### L5 overlapping subimage regression coverage (2026-12-15)

- Added diffuse and specular tests using source and destination as horizontally shifted subimages of the same backing RGBA image. These cases exercise partial memory overlap, non-zero destination bounds, and parent-image row stride rather than only exact in-place aliasing.
- Each test compares the shared-storage render against an independent-source reference over the destination/source intersection.
- Runtime execution remains pending. Snapshot allocation policy and broader resource limits remain open.


### L5 snapshot bounds and stride regression (2026-12-15)

- Added a focused snapshot-helper test using a non-zero-origin parent RGBA image and a bounded subimage. It verifies that the clone preserves the exact logical rectangle and every RGBA sample while producing a compact independent stride.
- Existing overlapping-subimage tests cover inherited parent stride and shifted source/destination rectangles. The helper is therefore now exercised with both non-zero origins and non-compact source rows.
- Resource accounting is not yet wired into the direct lighting renderer signatures. The repository's temporary-surface budget is owned by the filter execution pipeline; adding a safe budget-aware lighting snapshot requires plumbing that budget through the primitive dispatch rather than inventing an untracked local limit. Keep this as an explicit follow-up before L5 acceptance.


### L5 budgeted source snapshot integration (2026-12-15)

- Filter-pipeline DiffuseLighting and SpecularLighting now allocate the source-height snapshot through the existing `temporarySurfaceBudget` auxiliary-surface allocator. The snapshot is released with the primitive's auxiliary resources on both success and error paths.
- The filter pipeline calls internal render entry points with an already-stable source, avoiding the previous second unbudgeted clone. The standalone renderer entry points retain their defensive snapshot behavior for direct callers that may provide aliased surfaces.
- Added a paired budget-exhaustion regression: SourceGraphic and output allocation fit, but the additional snapshot does not; both lighting primitives must return `ErrTemporaryPixelLimit`, preserve destination bytes, restore the pixel budget, and unwind the filter stack.
- Go tests have not been executed in this environment. L5 remains open pending executable tests and independent SVG renderer comparison.


### L6 named-input and primitive-subregion integration (2026-12-15)

- Added end-to-end SVG tests for both `feDiffuseLighting` and `feSpecularLighting` where the lighting primitive consumes an earlier named `feFlood` result through `in`, rather than the implicit SourceGraphic input.
- Both tests set explicit `x`, `y`, `width`, and `height` on the lighting primitive and assert that rendered pixels are confined to that primitive subregion. They also check the expected lit color within the region.
- These tests exercise the filter graph input lookup, named-result lifetime, lighting renderer dispatch, and primitive-region clipping together. Test execution is still pending because this environment cannot resolve github.com for a local checkout.


### L7 fractional and anisotropic kernel-unit sampling (2026-12-15)

- Added regression coverage for `kernelUnitLength` as a single fractional value and as a two-axis anisotropic pair; parser results must preserve the specified axis values.
- Added planar-alpha-height tests comparing surface normals across fractional and non-integer kernel spacings, including non-uniform affine scale. Bilinear sampling should preserve the analytic planar gradient; under affine scale, the expected user-space gradient must scale with the transform and the inverse-transpose mapping must produce the corresponding normal.
- This is source-level coverage only until the Go test suite and an independent SVG renderer comparison can be run. Continue auditing the normative Sobel edge kernels and sampling semantics.


### L8 composed-affine fractional kernel regression (2026-12-15)

- Added a focused regression matrix combining fractional anisotropic `kernelUnitLength` with rotation, non-uniform scale, shear, and reflection.
- The planar alpha-ramp fixture checks the analytically expected normal after transformed kernel sampling and inverse-transpose conversion, extending the existing isolated shear and scale cases.
- This closes a source-level test-matrix gap only. Run the focused test and compare equivalent SVG fixtures with an independent renderer before accepting the behavior; L5 remains open.


### L8 surface-normal orientation correction (2026-12-15)

- Fixed a double sign inversion in Sobel and singleton-dimension normal construction. For an alpha height field that rises toward +X/+Y, the normal now points toward -X/-Y with positive Z, matching the SVG lighting surface normal convention.
- Updated the edge/corner and singleton analytical expectations and retained the affine inverse-transpose regression coverage.
- The correction is source-reviewed but not runtime-verified. Execute focused lighting tests, the complete Go suite, vet/race checks, and independent-renderer fixtures before closing L5.


### L9 lighting coefficient saturation semantics (2026-12-15)

- SVG 1.1 permits non-negative `diffuseConstant` and `specularConstant`; these coefficients are not capped at 1. The channel equations multiply the coefficient, the normal/light term, and the light-color channel before the final output channel is constrained to the representable range.
- Removed premature clamping of the scalar diffuse/specular coefficient products to 1. Diffuse output now saturates each final light-color channel; specular output saturates each final straight highlight channel before computing alpha and premultiplying.
- Added tinted-light regression cases with coefficients greater than 1. These distinguish correct per-channel saturation from prematurely clipping the scalar coefficient.
- Source-level tests are committed but not executed in a local Go environment. Verify with focused tests and independent renderer fixtures before accepting L4/L5.


### L10 spotlight limiting-cone extreme-angle regression (2026-12-15)

- Added analytic coverage for `limitingConeAngle=0` (on-axis acceptance and off-axis rejection) and `limitingConeAngle=180` (forward-hemisphere acceptance while retaining rejection behind the light).
- The cases also verify the configured focus exponent is applied to the axis/surface cosine.
- This is regression coverage for the current spotlight angular model, not a claim that the 4×4 pixel coverage approximation is a normative SVG algorithm. Subpixel edge quality still requires independent-renderer comparison.
- The new Go test has been committed but not executed in this environment.


### L11 specular linearRGB output regression (2026-12-15)

- Added a flat-surface distant-light fixture with a non-white lighting-color and a non-axis-aligned half vector to compare sRGB and linearRGB execution.
- The expected result checks that the lighting-color channel is decoded to linear light before the specular equation, encoded for the RGBA output afterward, and premultiplied using the resulting straight-color alpha.
- Diffuse lighting already has a corresponding sRGB/linearRGB contrast fixture; this closes the missing specular-side source-test gap.
- The new test is committed but has not been executed. Pipeline-wide color-space transitions and independent-renderer comparison remain required for acceptance.


### L12 point-light distance semantics (2026-12-15)

- Added paired DiffuseLighting and SpecularLighting regressions that move a point light farther away along the same ray while preserving its direction to the sampled surface.
- The output must remain identical: SVG lighting uses the normalized point-to-surface direction in the lighting equation and does not introduce an inverse-square distance attenuation term.
- Tests are committed but not executed. This verifies source-level renderer intent; independent renderer comparison and full Go test execution remain pending.


### L13 scale-safe lighting vector normalization (2026-12-15)

- Replaced squared-length accumulation with nested `math.Hypot` for 3D vector length, preventing overflow/underflow for representable finite coordinate magnitudes.
- Removed the fixed `1e-12` zero-length cutoff from direction normalization. Only an exact zero vector is directionless; very small but nonzero point/spot-light vectors retain their mathematically defined direction.
- Added point-light direction regressions at approximately `1e-15` and `1e200` distance scales.
- Source changes and tests are committed but not executed. Verify with focused lighting tests and the full suite before closing the item.


### L14 overflow-safe light-direction differences (2026-12-15)

- Point-light and spotlight direction vectors are now computed after scaling finite coordinates before subtraction, avoiding overflow from opposite-sign coordinates near the float64 limit.
- Direction validity is separated from representability of the scalar distance: a finite-coordinate pair can have a valid normalized direction even when its true distance exceeds float64 and is represented as +Inf. Lighting equations consume the direction, not a fabricated distance attenuation.
- Added PointLight and Spotlight regressions with coordinates near ±1e308. The tests are committed but not executed; run focused and full Go tests before accepting the change.


### L15 affine light-coordinate equivalence (2026-12-15)

- Added paired DiffuseLighting and SpecularLighting regressions for PointLight and SpotLight under a combined non-uniform scale, shear, and translation.
- Each transformed-user-space case is compared pixel-for-pixel with an identity-transform case whose light position and (for SpotLight) target are pre-mapped into device coordinates. This isolates light-coordinate transformation semantics from surface-normal behavior.
- The tests are committed but not executed. Follow up with rotation/reflection cases and independent renderer comparison.


### L16 scale-normalized affine normal transforms (2026-12-15)

- Replaced the absolute determinant cutoff (1e-12) with a determinant computed after normalizing the affine linear matrix by its largest coefficient. This accepts invertible transforms across very small and very large finite coordinate scales while still rejecting singular matrices.
- The inverse-transpose normal is constructed without forming the raw determinant. For small normalized determinants, the equivalent direction is scaled by the determinant magnitude before normalization, avoiding overflow in near-singular cases.
- Added regressions for uniform scales of 1e-200 and 1e200, a small nonzero determinant, and a near-singular normal whose unscaled inverse would overflow.
- Tests are committed but not executed. Continue with transformed DistantLight direction fixtures and independent renderer comparison.


### L17 DistantLight affine direction semantics (2026-12-15)

- Centralized DistantLight direction mapping in a shared helper used by both diffuse and specular renderers.
- The affine linear matrix transforms the direction's X/Y components; translation is excluded, and Z remains independent of the 2D transform before final normalization.
- Added rotation, reflection, non-uniform scale/shear, and translation-invariance regressions.
- Runtime Go tests and independent renderer comparison remain pending.


### L18 DistantLight extreme affine-scale stability (2026-12-15)

- Hardened the shared DistantLight direction transform by normalizing the input direction and scaling the complete transformed 3D vector before matrix multiplication/normalization.
- The common scale includes the untouched Z component, preserving its ratio to transformed X/Y. This avoids overflow for very large finite CTMs and underflow for very small invertible CTMs without changing the direction semantics.
- Added regressions for uniform affine scales of 1e-300 and 1e300, including explicit checks that the Z component remains dominant for tiny XY transforms and negligible for huge XY transforms.
- Source-level change and tests are committed. Local Go execution and independent-renderer comparison remain pending; L5 acceptance remains open.


### L18 follow-up: anisotropic, sheared, and near-singular DistantLight matrices (2026-12-15)

- Added table-driven DistantLight transform regressions for an extreme anisotropic scale (1e300 × 1e-20), large and small sheared reflections, and a near-singular matrix with a representable non-zero normalized determinant.
- Each case asserts successful conversion, finite components, and unit-length output. This extends the uniform extreme-scale coverage; it does not replace analytic output-vector checks or independent renderer comparison.
- Tests are committed but have not been executed. Continue with exact expected-direction assertions, PointLight/SpotLight transformed-coordinate range auditing, and runtime/reference-renderer validation. L5 remains open.


### L19 PointLight/SpotLight coordinate-range regression coverage (2026-12-15)

- Added a PointLight regression for two adjacent representable X coordinates near 1e308. It verifies that scale-before-subtract direction calculation preserves the non-zero +X direction and the representable distance rather than collapsing the pair to zero.
- Added a SpotLight angular-factor scale-invariance regression. Light, target, and surface coordinates are uniformly scaled by 1e-300 and 1e300; the angular attenuation must remain unchanged.
- These tests cover geometry helper semantics, not the complete CTM point-coordinate mapping or end-to-end raster output. Go execution and independent renderer comparison remain pending; L5 is not accepted.
- Next: audit affine point mapping and Z-coordinate handling in both diffuse/specular dispatch, then add renderer-level fixtures for transformed PointLight and SpotLight.


### L20 End-to-end affine PointLight/SpotLight rendering checks (2026-12-15)

- Added diffuse-lighting render equivalence cases for PointLight and SpotLight under quarter-turn rotation, reflection, and combined shear/non-uniform scale. Each transformed user-space light is compared against the equivalent device-space light rendered with the identity transform.
- Added the same matrix of render-level equivalence checks to SpecularLighting, including transformation of both SpotLight source and pointsAt target while retaining their independent Z coordinates.
- These are focused center-pixel equivalence tests over an opaque flat height field. They do not establish full SVG filter primitive conformance or renderer interoperability. Go execution remains pending.
- Next: extend the matrix to non-zero source bounds, translated filter regions, and non-flat alpha height fields; then run focused Go tests and reference-renderer comparisons.


### L21 Non-flat lighting surfaces and non-zero image origins (2026-12-15)

- Added a shared render regression matrix using a deterministic non-flat alpha height field on image bounds with a negative X origin and positive Y origin.
- The matrix exercises PointLight and SpotLight through both DiffuseLighting and SpecularLighting, comparing affine-transformed user-space lights/targets against equivalent device-space coordinates under identity transform.
- Multiple interior pixels are compared to exercise local Sobel gradients and ensure the test is not limited to a flat surface's constant normal.
- Filter primitive subregion clipping and independent renderer comparison are still separate pending work. Go test execution remains unverified.
- Next: add explicit primitive-region clipping/offset tests and verify sampling behavior at source boundaries.


### L22 Lighting destination intersection and clipped-subimage checks (2026-12-15)

- Added a destination-clipping regression matrix for PointLight and SpotLight in both DiffuseLighting and SpecularLighting.
- The fixture uses non-zero/negative source bounds and a smaller destination SubImage backed by a larger sentinel-filled RGBA image. Pixels inside the destination clip are compared byte-for-byte with a full-bounds render; pixels outside the clip must remain untouched.
- This validates the primitive renderer's dst/src bounds intersection and SubImage PixOffset handling. It is not the SVG filter primitive x/y/width/height subregion pipeline; that remains a separate follow-up.
- Next: trace the filter pipeline's primitive-region application and add end-to-end x/y/width/height clipping tests, including fractional boundaries and filterUnits/objectBoundingBox cases. Go execution and external renderer comparison remain pending.


### L23 — CI queue policy audit (2026-12-20; reconciled)

- The current `.github/workflows/go.yml` uses workflow/ref concurrency with `cancel-in-progress: false`. It deliberately preserves queued and running checks instead of cancelling an older run when a newer main commit arrives.
- This does not solve hosted-runner starvation: current push runs remain pending with no jobs. Do not describe the policy as keeping only the newest run, and do not infer test results from queue state.
- Lighting coordinate-frame work was subsequently completed in L28. The current outstanding work is runtime verification, vet/race, and independent-renderer parity, not the old pre-integration task.


## L24 Sobel edge kernels with offset image origins (2026-12-15)

- Added a full nine-position Sobel matrix (four corners, four edges, interior) on an RGBA height field whose bounds are `image.Rect(-3, 5, 2, 10)`.
- The fixture uses a planar alpha ramp and asserts the same analytically normalized surface normal at every position, verifying edge/corner coefficient tables and PixOffset handling when both origin coordinates are non-zero (including a negative X origin).
- Existing tests already cover zero-origin edge tables and non-zero-origin singleton dimensions; this closes the ordinary 2D offset-origin matrix gap.
- Next: test transformed Sobel stencils at boundary positions and add render-level fractional primitive-region tests. External renderer comparison remains pending.


### L25 Affine Sobel edge sampling on offset-origin surfaces (2026-12-15)

- Added a full nine-position corner/edge/interior matrix on a non-zero-origin alpha plane, with a mild shear (`matrix{a:1,b:0,c:0.2,d:1}`).
- The test verifies that affine-mapped Sobel kernel offsets and inverse-transpose normal conversion recover the same device-space plane normal at all nine positions.
- This supplements the identity-transform offset-origin matrix and the existing interior affine inverse-transpose test. It is a synthetic geometry regression, not an external renderer conformance result.
- Next: extend affine boundary coverage to rotation/reflection and non-unit anisotropic kernelUnitLength, then verify primitive subregion edge pixels through the complete filter graph.


### L26 Anisotropic Sobel edge spacing on offset-origin surfaces (2026-12-15)

- Added a nine-position corner/edge/interior matrix for a planar alpha field on `image.Rect(-5, 4, 6, 15)`.
- Exercises fractional isotropic (`0.5 × 0.5`), fractional anisotropic (`0.5 × 1.75`), and non-integer anisotropic (`1.25 × 2.5`) kernelUnitLength values at all boundaries.
- The analytic plane normal is invariant across stencil spacing; tolerance accounts for 8-bit alpha quantization and bilinear interpolation.
- This remains axis-aligned transform coverage. Rotation/reflection require a separate audit because the current edge-table selection is based on device-space image edges while stencil axes are transformed.


### L33 Affine anisotropic kernel reference fixture (2026-12-15)

- Added `testdata/filter-lighting-reference/diffuse-affine-anisotropic-kernel.svg` to exercise `feDiffuseLighting` with a fractional anisotropic `kernelUnitLength` under a target transform combining translation, rotation, and skew.
- The fixture also crosses objectBoundingBox filter/primitive units, a fractional primitive subregion, PointLight coordinates, and linearRGB output. It is included in the existing librsvg-versus-project comparison script at its declared 128×96 output size.
- This is reference-corpus expansion, not a conformance result. Run the complete comparison harness in a provisioned Go+librsvg environment; inspect alpha bounds and per-channel differences separately. Record renderer/toolchain versions and investigate any mismatch before acceptance.
- Next: add the corresponding SpecularLighting anisotropic-kernel fixture, then execute all reference fixtures and focused/full Go validation. Keep the runner-allocation CI waiver unchanged.

### L34 Affine anisotropic SpecularLighting reference fixture (2026-12-15)

- Added `testdata/filter-lighting-reference/specular-affine-anisotropic-kernel.svg`, pairing the L33 diffuse fixture with `feSpecularLighting`, SpotLight cone/focus behavior, fractional anisotropic `kernelUnitLength`, objectBoundingBox primitive coordinates, and a translated/rotated/skewed target.
- Registered the fixture in the same independent-renderer harness. The reference corpus now has matching affine anisotropic-kernel cases for both lighting primitives, while retaining all three light-source families across the overall matrix.
- No renderer output or test pass is claimed until the harness and Go tests execute. When run, inspect alpha coverage, highlight premultiplication, color-space behavior, and transformed boundary pixels separately.
- Next: execute the reference harness and focused/full Go validation in a provisioned environment; use concrete mismatches to drive fixes rather than broad speculative changes. Then audit other SVG 1.1 filter primitives and non-lighting modules against normative requirements.

### L35 — Close Lighting validation evidence and resume the primitive conformance matrix (2026-12-15)

- L34 fixture authoring is complete, but L32/L34 acceptance is not: no focused/full Go execution or independent-renderer comparison is recorded. Keep both lighting primitives at **Implemented — unverified** until those gates run; do not infer success from the fixture corpus.
- Preserve the seven-fixture reference corpus and run it unchanged in a provisioned Go+librsvg environment. Record Go/librsvg versions, exact command, exit status, alpha-bound differences, channel differences, and any accepted tolerance rationale. Run focused lighting tests before go test ./... and go vet ./....
- In parallel, begin the broader SVG 1.1 Filter Effects audit at the primitive-contract layer: for every primitive, inventory required/optional attributes, defaults, input-name semantics, primitiveUnits/primitive subregion behavior, color-interpolation rules, result naming, invalid-value handling, and allocation bounds. Trace each row to parser, dispatch, renderer, and tests.
- First implementation slice: strengthen lighting parser default-value and optional-attribute assertions (surfaceScale, diffuse/specular constants and exponent, kernelUnitLength, lighting-color, light-source defaults, and omitted limitingConeAngle) before expanding to the next primitive family.
- Exit criteria: no lighting acceptance claim without executed tests and recorded reference results; every audited primitive row has explicit evidence or a named gap. Keep SVG 2 additions separate from the SVG 1.1 denominator.


### L35 progress — lighting defaults and optional cone semantics (2026-12-15)

- Added parser regressions for the SVG defaults of surfaceScale, diffuseConstant/specularConstant/specularExponent, kernelUnitLength, lighting-color, and all three light-source attribute families.
- Added explicit checks that an omitted SpotLight limitingConeAngle remains absent (no cone), while explicit 0° and 180° values remain present and valid. This guards the semantic distinction between omission and an explicit zero-degree cone.
- These are authored source-level tests only. No Go execution or librsvg comparison is claimed. Continue with attribute grammar/range boundary auditing, then start the primitive-contract matrix for non-lighting filter primitives.


L35 follow-up (2026-12-15): expanded kernelUnitLength parser coverage for a single value (which must populate both axes), comma-separated anisotropic values, and whitespace-separated anisotropic values. This verifies the SVG number-optional-number parsing path; tests remain unexecuted and lighting acceptance remains open.


### Lighting transform follow-up — protocol inventory L58–L61 (2026-12-15)

- L58 adds full-pipeline DiffuseLighting and SpecularLighting coverage for a transformed SpotLight axis and narrow limiting-cone boundary, comparing nested and composed transforms and requiring visible, partially covered output.
- L59 adds full-pipeline DistantLight coverage for nested rotation/reflection plus shear, again comparing against the equivalent composed matrix.
- L60 adds an analytical DiffuseLighting check for affine-transformed DistantLight direction, the retained Z component, expected flat-surface intensity, and translation invariance.
- L61 adds the corresponding SpecularLighting half-vector, highlight-alpha, and premultiplied-RGB calculation, plus translation invariance.
- All four items are source-level regression additions only. They have not been run; no independent renderer comparison or Lighting acceptance is claimed.

Next implementation/verification slice:
1. Audit DistantLight azimuth/elevation defaults and legal boundary values through parser and raster paths.
2. Cross the lighting input matrix (SourceGraphic, SourceAlpha, named results) with effective sRGB/linearRGB, both lighting primitives, and all three light-source types; avoid duplicating existing equivalent cases.
3. Execute focused tests, go test ./..., go vet ./..., race checks, and the existing versioned librsvg fixture corpus in a provisioned Go environment.
4. Record exact commands, toolchain/renderer versions, pixel/alpha differences, and accepted tolerances. Keep L1–L5 acceptance open until this evidence exists.


### DistantLight angle boundary follow-up — protocol inventory L62 (2026-12-15)

- Parser tests now cover negative and multi-turn azimuth values plus the inclusive -90°/+90° elevation endpoints.
- Geometry tests check azimuth periodicity and the expected vertical direction at both elevation endpoints.
- These are source-level tests only. Execute them with the complete Lighting suite before treating angle semantics as accepted.
- Next: close the combined SourceGraphic/SourceAlpha/named-result × sRGB/linearRGB × diffuse/specular × distant/point/spot test matrix without duplicating existing cases.


### Lighting color-space matrix — protocol inventory L63 (2026-12-15)

- `filter_lighting_render_test.go`: DiffuseLighting now checks sRGB versus linearRGB output for DistantLight, PointLight, and SpotLight.
- `filter_lighting_specular_test.go`: SpecularLighting checks the same light-source/color-space cross-product, visible output, and premultiplied channel bounds.
- Existing L52–L56 tests cover alpha-derived height semantics and SourceGraphic/SourceAlpha/named identity-alpha inputs. L63 is intentionally a renderer-level color-space matrix, not a claim that every input combination is already tested end-to-end.
- Status: **Implemented — unverified**. Execute the focused tests and compare with a pinned independent renderer.
- Next: end-to-end named-result and SourceAlpha cases for PointLight/DistantLight across sRGB and linearRGB; then capture versioned renderer evidence and close remaining matrix gaps.


### End-to-end input/color-space equivalence — protocol inventory L64 (2026-12-15)

- Added Render-pipeline tests for DiffuseLighting and SpecularLighting with SourceGraphic, SourceAlpha, and named `feFlood` result inputs.
- Crosses both `sRGB` and `linearRGB`; verifies visible output and exact center-pixel RGBA equivalence for equal alpha-height fields.
- Current integration fixture uses DistantLight. PointLight/SpotLight end-to-end input combinations and non-uniform alpha fields remain open.
- Status: **Implemented — unverified**; test execution and independent renderer comparison are still required.
- Next: extend input equivalence to PointLight/SpotLight and non-uniform alpha geometry, then capture pinned librsvg reference evidence.


### Full light-source/input/color-space cross-product — protocol inventory L65 (2026-12-15)

- End-to-end Render tests now cover DiffuseLighting and SpecularLighting across DistantLight, PointLight, and SpotLight.
- For each source, tests cross SourceGraphic, SourceAlpha, and named `feFlood` result inputs with sRGB and linearRGB.
- Equivalent half-opacity alpha-height inputs must yield identical center-pixel RGBA and non-empty output.
- This does not yet cover spatially varying alpha surfaces, arbitrary filter graph ordering, or independent renderer conformance.
- Status: **Implemented — unverified**. Test execution and pinned librsvg comparison remain pending.
- Next: add non-uniform alpha-height end-to-end fixtures and audit defaults, result-name resolution, and subregion clipping.


### Non-uniform alpha height through filter graphs — protocol inventory L66 (2026-12-15)

- Added Render-level DiffuseLighting and SpecularLighting fixtures using a horizontal alpha gradient to generate non-uniform surface heights.
- Each fixture exercises DistantLight, PointLight, and SpotLight and requires non-empty, spatially varying output.
- Status: **Implemented — unverified**. Execution and independent renderer comparison remain pending.
- Next: audit default filter input and named-result resolution semantics, then test primitive subregion clipping and filter-region interactions.


### Lighting primitive subregion clipping — protocol inventory L67 (2026-12-15)

- Added end-to-end clipping tests for DiffuseLighting and SpecularLighting with explicit user-space filter and primitive units.
- Confirms visible interior pixels and transparent pixels outside the primitive's declared subregion.
- Partial/disjoint filter-region intersection and fractional/negative subregion boundaries remain open.
- Status: **Implemented — unverified**; execution and reference-renderer comparison are pending.
- Next: test filter-region/primitive-subregion intersection and non-uniform alpha named-result chains.


### Lighting filter-region intersection — protocol inventory L68 (2026-12-15)

- Added a dedicated Render-level test for outer filter-region clipping of DiffuseLighting and SpecularLighting.
- Covers partial intersection and fully disjoint filter-region/primitive-subregion geometry.
- Status: **Implemented — unverified**; no Go execution or independent renderer comparison is claimed.
- Next: test negative/fractional primitive boundaries under outer clipping and audit invalid/forward named-result resolution.


### Fractional/negative Lighting region intersection — protocol inventory L69 (2026-12-15)

- Added a combined primitive/filter clipping case for both Lighting primitives.
- Primitive subregion includes a negative X origin and fractional bounds; the outer filter region is also fractional.
- Checks visible pixels within the conservative rasterized intersection and transparency outside it.
- Status: **Implemented — unverified**; execution and independent renderer validation remain pending.
- Next: audit duplicate, missing, and forward named-result behavior, then cover result reuse after intervening filter primitives.


### Lighting named-result redefinition — protocol inventory L70 (2026-12-15)

- Added an end-to-end result-name reuse case for both Lighting primitives.
- A named height field is redefined after an intervening primitive; the Lighting output must follow the latest definition's spatial region.
- Status: **Implemented — unverified**; no test execution or independent renderer result is claimed.
- Next: audit forward and unresolved input references against normative semantics and a pinned independent renderer.


### Unresolved/forward Lighting inputs — protocol inventory L71 (2026-12-15)

- Added end-to-end tests for both Lighting primitives.
- Forward result references compare to omitted `in` on the first primitive; nonexistent result references compare to omitted `in` on a subsequent primitive.
- Expectations follow Filter Effects' "treated as if no result was specified" rule; SVG 1.1 historically describes forward references as errors, so compatibility evidence should be recorded separately.
- Status: **Implemented — unverified**; no execution or renderer comparison is claimed.
- Next: cover all six built-in filter input keywords and verify filter-local result scope/nested filter isolation.


### Lighting built-in input alpha matrix — protocol inventory L72 (2026-12-15)

- Added both Lighting primitives' coverage across all six built-in input keywords, using alpha-equivalence controls where the input images should define the same height field.
- Corrected generic filter input resolution for missing and forward named results: they now behave like omitted inputs instead of producing a hard error.
- First-primitive unresolved references now trigger SourceGraphic allocation, preserving the specified fallback when filters otherwise start with a paint-only or input-independent path.
- Updated the generic feTile regression to test default fallback semantics.
- Status: **Implemented — unverified**; no Go execution or reference-renderer comparison is claimed.
- Next: validate Lighting backdrop scope, paint-server alpha, clipping, and transforms.

### Lighting named-result scope — protocol inventory L73 (2026-12-15)

- Added both Lighting primitives' coverage for result-name case sensitivity (`Height` versus `height`) and result visibility limited to one filter invocation.
- Tests use omitted-`in` controls for normative fallback.
- Current implementation stores named surfaces in a per-invocation map and uses exact string keys; regression coverage is now recorded.
- Status: **Implemented — unverified**; no Go execution or independent renderer comparison is claimed.
- Next: nested filter execution through feImage, backdrop frame isolation, and extended result-chain ordering.

### Nested feImage result isolation — protocol inventory L74 (2026-12-15)

- Added nested-rendering coverage for DiffuseLighting and SpecularLighting.
- A filter applied to an feImage fragment must have an independent named-result namespace.
- Nested execution must not replace or corrupt the outer filter's already-produced named surfaces.
- Status: **Implemented — unverified**; no Go execution or external renderer comparison is claimed.
- Next: BackgroundImage/BackgroundAlpha scope under nested rendering, deeper feImage nesting, and FillPaint/StrokePaint alpha.

### Lighting backdrop scope — protocol inventory L75 (2026-12-15)

- Added integration tests for both Lighting primitives consuming the caller's BackgroundAlpha after nested feImage execution.
- Inner filters read BackgroundImage and BackgroundAlpha; they must not split or replace the caller's pinned backdrop pair.
- Full output comparison is used rather than checking a single pixel.
- Status: **Implemented — unverified**; no Go execution or external renderer comparison is claimed.
- Next: explicit backdrop-region intersections and unavailable/disabled ancestor frames.

### Lighting backdrop region inventory — L76 (2026-12-15)

- Added both `BackgroundImage` and `BackgroundAlpha` as height-map sources for DiffuseLighting and SpecularLighting.
- Validates that an explicit `enable-background` region produces the same height field as a half-opacity flood clipped to the identical rectangle.
- Uses full pixel-buffer equivalence across the viewport.
- Status: **Implemented — unverified**; no Go execution or independent renderer comparison is claimed.
- Next: Lighting under unavailable nearest-new scopes and transformed/fractional region boundaries.


### Lighting unavailable nearest-new scope — protocol inventory L77 (2026-12-15)

- Added `background_lighting_unavailable_nearest_new_scope_test.go` for DiffuseLighting and SpecularLighting.
- Evaluates an `feImage`-referenced target while an ancestor `enable-background="new"` frame is available but the nearest nested `new` frame has an empty explicit region.
- The control render omits the referenced target Filter; the filtered render must preserve the caller's outer red backdrop, proving Lighting does not fall through to an available ancestor frame.
- Status: **Implemented — unverified**; focused Go execution and independent SVG 1.1 renderer comparison remain pending.
- Next: add transformed and fractional explicit-region boundaries for both Lighting primitives, including negative origins and partial viewport intersection; then audit FillPaint/StrokePaint alpha interactions.


### Lighting fractional negative backdrop region — protocol inventory L78 (2026-12-15)

- Added `filter_lighting_background_fractional_negative_region_render_test.go`.
- Covers DiffuseLighting and SpecularLighting with both BackgroundImage and BackgroundAlpha as height-map inputs.
- Compares the explicit `enable-background="new -1.5 0.5 5.25 3.5"` region against an equivalent half-alpha flood using identical fractional/negative bounds.
- Uses a user-space filter and primitive region extending beyond the viewport to exercise clipping at the viewport edge.
- Status: **Implemented — unverified**; Go execution and independent SVG renderer comparison remain pending.
- Next: apply affine transforms to the scope owner and test transformed backdrop-region mapping; then cover FillPaint/StrokePaint alpha.


### Lighting affine-transformed backdrop region — protocol inventory L79 (2026-12-15)

- Added `filter_lighting_background_affine_transform_render_test.go`.
- Covers translation, non-uniform scaling, rotation, and a general affine matrix including shear and translation.
- Exercises DiffuseLighting and SpecularLighting with both BackgroundImage and BackgroundAlpha inputs.
- Compares each transformed backdrop-derived height field against an equivalent filter-local half-alpha flood under the same group transform.
- Status: **Implemented — unverified**; Go execution and independent renderer comparison remain pending.
- Next: verify transform-list ordering and nested transformed scope composition, then cover FillPaint/StrokePaint alpha.


### Lighting transform-list ordering and nested scope composition — protocol inventory L80 (2026-12-15)

- Added `filter_lighting_background_transform_order_scope_render_test.go`.
- Compares translate-then-scale and scale-then-translate transform lists with their corresponding affine matrices; the differing translation components make order observable.
- Compares nested translated/scaled enable-background scopes with the equivalent flattened matrix transform.
- Covers DiffuseLighting and SpecularLighting with both BackgroundImage and BackgroundAlpha.
- Status: **Implemented — unverified**; Go execution and independent renderer comparison remain pending.
- Next: audit FillPaint/StrokePaint alpha semantics for Lighting, including paint-server alpha and fallback behavior.


### Lighting FillPaint/StrokePaint alpha semantics — protocol inventory L81 (2026-12-15)

- Added `filter_lighting_fill_stroke_paint_alpha_render_test.go`.
- Covers FillPaint and StrokePaint alpha against SourceGraphic for both DiffuseLighting and SpecularLighting.
- Exercises fill-opacity, stroke-opacity, element opacity, gradient stop opacity, and paint-component independence when the opposite fill/stroke component also contributes to SourceGraphic.
- Full pixel-buffer comparisons verify that Lighting height fields follow the selected built-in input's alpha rather than its RGB values or the other paint component.
- Status: **Implemented — unverified**; Go execution and independent SVG renderer comparison remain pending.
- Next: add pattern paint-server alpha holes and fallback/none paint cases, then verify paint alpha under clip, mask, and transforms.


### Lighting pattern alpha holes and none/fallback paints — protocol inventory L82 (2026-12-15)

- Added `filter_lighting_pattern_none_fallback_paint_render_test.go`.
- Covers patterned FillPaint and StrokePaint with transparent tile cells, including pattern-child and element opacity.
- Verifies explicit `fill="none"` and `stroke="none"` produce transparent Lighting height inputs.
- Verifies unresolved paint-server references with solid fallback paints preserve the same Lighting alpha as SourceGraphic.
- Exercises DiffuseLighting and SpecularLighting with full pixel-buffer comparisons.
- Status: **Implemented — unverified**; Go execution and independent SVG renderer comparison remain pending.
- Next: test paint built-ins through clip-path, mask, and affine target transforms; audit SVG2 paint fallback parsing against the normative grammar.


### Lighting paint built-ins with clip-path and masks — protocol inventory L83 (2026-12-15)

- Added `filter_lighting_paint_clip_mask_render_test.go`.
- Compares FillPaint/StrokePaint Lighting results with SourceGraphic for matching effective paint alpha after clip-path and mask processing.
- Covers clip-path, alpha mask, luminance mask, combined clip-plus-mask, and a transformed masked stroke.
- Exercises both DiffuseLighting and SpecularLighting with full pixel-buffer comparisons.
- Status: **Implemented — unverified**; Go execution and independent SVG renderer comparison remain pending.
- Next: inspect and test SVG2 paint fallback tokenization separately; then combine pattern alpha holes with clip/mask and transformed paint-server coordinates.


### Pattern paint alpha holes composed with clip, masks, and transforms — L84 (2026-12-15)

- Added `filter_lighting_pattern_clip_mask_render_test.go`.
- Covers FillPaint pattern transparency with clip-path and alpha mask; StrokePaint pattern transparency with luminance mask.
- Adds combined clip + alpha mask and a transformed pattern using patternTransform.
- Compares complete pixel buffers against SourceGraphic for both DiffuseLighting and SpecularLighting.
- Status: **Implemented — unverified**; Go execution and independent renderer comparison remain pending.
- Next: audit SVG2 paint fallback parsing and its invalid/missing-server boundary behavior, then expand patternTransform matrix coverage.


### SVG2 paint-server fallback parsing and filter input integration — L85 (2026-12-15)

- Updated `engine.go` with a dedicated SVG paint-server parser for local-fragment `url(...)` values and optional color/`none` fallback.
- Supports quoted local fragment URLs, CSS functional-color fallback values, and `currentColor`.
- Distinguishes omitted/`none` fallback (transparent when the server is unresolved) from malformed declarations.
- Invalid paint declarations leave the inherited paint unchanged; valid unresolved references use their explicit fallback rather than an inherited paint.
- Added `paint_fallback_test.go` for grammar, malformed URL/fallback rejection, style resolution, and inheritance behavior.
- Added `paint_fallback_render_test.go` to compare filtered FillPaint/StrokePaint output from unresolved references against equivalent literal colors.
- Existing Lighting fallback regression cases now exercise the corrected style parser as well.
- Status: **Implemented — unverified**; Go tests and independent SVG renderer comparison remain pending.
- Next: verify successful paint-server resolution takes precedence over fallback; extend fallback behavior to pattern/gradient reference cycles and Lighting's full-pixel output.


- Follow-up coverage: `filter_lighting_paint_fallback_current_color_render_test.go` compares FillPaint/StrokePaint `currentColor` fallbacks against SourceGraphic for both Lighting primitives.
- Follow-up coverage: parser tests verify resolved gradient/pattern servers override fallback colors, while unresolved `none` fallback remains transparent.


- External and relative paint IRIs are retained as unresolved references instead of being discarded, allowing their explicit fallback paint to be selected when external resource loading is unavailable. Added parser regression cases for relative and absolute external IRIs.


### SVG2 paint fallback with Gradient/Pattern href inheritance and cycles — L86 (2026-12-15)

- Added `paint_fallback_reference_resolution_render_test.go`.
- Verifies a resolved multi-level Gradient href chain overrides the supplied fallback color.
- Verifies a resolved multi-level Pattern href chain overrides the supplied fallback color.
- Verifies cyclic Gradient and Pattern references fall back to the explicit SVG2 paint color when the paint server cannot resolve.
- Uses full RGBA pixel-buffer equality against equivalent no-fallback or literal-color documents.
- Status: **Implemented — unverified**; Go tests and independent SVG renderer comparison remain pending.
- Next: exercise fallback resolution in Lighting FillPaint/StrokePaint with valid inherited servers and cyclic/unresolved servers, then check external IRI fallback and nested Use/context paint.


- Lighting follow-up: `filter_lighting_paint_fallback_reference_render_test.go` compares FillPaint/StrokePaint against SourceGraphic for cyclic Gradient/Pattern fallbacks and resolved inherited Gradient/Pattern servers, under both DiffuseLighting and SpecularLighting.


## L2216 — Affine lighting sampling-grid acceptance tests

### Normative basis

SVG 1.1 Second Edition §15.14 defines the implicit pixel grid in filter-effects coordinates (the coordinate system established by `primitiveUnits`). When that grid does not align with the effective `filterRes` grid, the input is temporarily rescaled to the kernel grid, Sobel is evaluated there, and the result is resampled to the original resolution. The specification recommends suitable interpolation (for example bilinear or bicubic) but does not mandate one universal interpolation kernel.

### Test-model correction

The existing L2212/L2213 helper tests construct an alpha ramp directly in device-raster coordinates, then pass a non-identity transform and expect the untransformed device-raster gradient at every edge. This is a useful affine algebra probe, but it is not by itself a complete SVG conformance fixture: it does not explicitly model the primitiveUnits coordinate grid, temporary input resampling, transformed source support, or the final resampling step.

Do not loosen tolerances or rewrite the expected normal merely to make these tests pass. First separate the following cases:

1. **Aligned-grid control:** identity transform and aligned kernel/filter pixel grids; verify all nine normative Sobel support classes (interior, four edges, four corners).
2. **Affine coordinate control:** define a planar alpha function in filter-effects coordinates, map it through the full affine transform, and derive expected derivatives with the chain rule. Keep the sampled region large enough that all kernel taps are supported.
3. **Resampling case:** deliberately misalign the kernel grid and device/filter raster grid; test the documented temporary resampling and return-to-output-grid behavior. Treat interpolation choice as implementation-specific within documented tolerance.
4. **Clipped-support case:** clip the transformed source at each side and corner; derive the effective boundary on the actual intermediate grid rather than assuming device-axis edge labels remain valid after rotation/shear.
5. **Renderer fixtures:** exercise the same cases through SVG documents and compare librsvg output, recording renderer version and per-channel diffs. Renderer comparison is corroborating evidence, not a replacement for the normative model.

### Acceptance gates

- Keep L2212/L2213 marked authored/unverified until their coordinate assumptions are rewritten or justified by the model above.
- Do not change production edge-kernel selection until a failing aligned/affine/resampling case isolates the defect.
- Keep related unit tests in `filter_test.go`; extend the existing reference fixture corpus rather than creating one file per tiny variation.
- Run focused lighting tests, `go test ./...`, `go vet ./...`, and the independent renderer script before marking this work accepted.

**Status:** test-model audit documented; production change 0%; test execution 0%; renderer comparison 0%; conformance acceptance 0%.


## L2217 — Rotated edge-classification mismatch candidate

A concrete coordinate-frame risk is now isolated in `svgFilterSurfaceNormalForTransform`:

- The 3×3 taps are laid out in kernel/user axes: the column offset follows `(transform.a, transform.b)`, and the row offset follows `(transform.c, transform.d)`.
- The selected Sobel table is currently chosen from device-raster predicates (`x == Min.X/Max.X-1`, `y == Min.Y/Max.Y-1`).
- Under a 90° rotation, the device top/left boundaries map to different kernel-grid sides. For example, at a device top-left corner, the available tap directions are not generally the same row/column half-plane assumed by the device top-left Sobel table.
- Under shear, the device-raster rectangle maps to a parallelogram in kernel coordinates; its clipped support cannot in general be represented by one of the axis-aligned eight edge/corner tables without an intermediate-grid resampling/support model.

This is a source-level defect candidate, not yet a reproduced output failure. The next focused test should explicitly enumerate which of the nine kernel taps lie inside the source for a 90° rotation, compare that support mask with the chosen coefficient table, and then test a sheared case. Keep the planar-ramp normal assertions, but do not use them as the only oracle: assert support-mask/table correspondence separately.

Do not patch table selection by merely swapping top/left labels for 90° rotations; arbitrary affine shear has no such simple permutation. A general fix likely requires evaluating the Sobel operator on the normative implicit kernel grid (including the required resampling and clipped support), then resampling the lighting result to the output grid.

**Status:** source-level mismatch candidate identified; reproducing test 0%; production fix 0%; runtime/renderer verification 0%.


## L2218 — Rotated kernel support-mask regression

Added `TestSVGFilterLightingRotatedKernelEdgeSupportUsesKernelAxes` to the existing `filter_test.go`. It uses a constant-alpha height field and a quarter-turn affine transform, then checks the +Z normal at all four corners and the four edge midpoints. A constant field has zero gradient; a non-zero X/Y normal component indicates that the selected edge/corner Sobel table does not match the transformed kernel's available tap support.

The test is source-authored only. It has not been executed locally or by CI. Do not change production code until the focused test result is available and the intermediate-grid/resampling semantics are reconciled with SVG 1.1 §15.14.

**Status:** regression authored 100%; local execution 0%; CI execution 0%; production fix 0%; independent renderer comparison 0%; acceptance 0%.


### L2218 follow-up — quarter-turn support arithmetic

A source-level hand calculation now makes the regression's expected signal concrete (still not a runtime test result). For the matrix `{a:0,b:1,c:-1,d:0}` at the device top-left pixel, the tap coordinates are `(cx-(row-1), cy+(col-1))`. With a rectangular source, only rows 0–1 and columns 1–2 are in bounds. The existing device-`top-left` table instead places its nonzero coefficients in rows 1–2 and columns 1–2. On a constant nonzero alpha field, the selected `ky` coefficients therefore accumulate `-3h`; the corner factor `2/3` leaves `dv=-2h`, rather than zero. The inverse-transpose step turns that into a nonzero X component of the normal (approximately `-0.708` for alpha 128/255 and unit surface scale).

This is a deterministic derivation from the current coefficient table and sampling-coordinate expressions, not an executed test. It strongly predicts that L2218 will fail at the top-left subtest before any production fix. For this exact quarter-turn, the support pattern corresponds to the kernel-grid bottom-left class, not device top-left. Do not generalize this simple class remapping to arbitrary rotations/shears: fractional bilinear footprints and the normative implicit-grid resampling still need a separate model.

**Updated evidence status:** source-level mismatch derivation 100%; runtime reproduction 0%; general affine solution 0%; production fix 0%; CI 0%.


### L8 — Normative kernel-grid resampling and affine boundary conformance (2026-12-20)

- Re-read SVG 1.1 Second Edition §15.14. When the implicit pixel grid established by `kernelUnitLength` does not match the filter image grid, the input image is temporarily rescaled to the kernel grid, the 3×3 Sobel operation is applied on that resampled image, and the result is resampled back. Bilinear or bicubic interpolation is recommended for high-quality viewers.
- The current implementation instead samples bilinearly at transformed kernel offsets in the device raster, while selecting one of the nine Sobel coefficient tables from device-space `x/y` edge flags. This is not equivalent in general to the normative resample → kernel-grid Sobel → resample-back pipeline under rotation, reflection, shear, and anisotropic units.
- Static numerical reproduction of the existing L2218 quarter-turn/flat-alpha fixture shows a non-zero derivative at the top-left device corner: the device-space top-left coefficient table is applied although the transformed kernel footprint has a different missing-tap pattern. This is a diagnostic mirror of the current source algorithm, not a Go test execution.
- Do not patch this by merely permuting the nine edge tables. That can address signed axis permutations but does not solve fractional/sheared support or interpolation onto the implicit grid.
- **Implementation status:** 0%. **Regression probes:** L2212/L2213/L2218/L2222 authored; not runtime-verified. **Acceptance:** 0%.
- **Implementation sequence:** define the filter-effects-to-kernel-grid mapping from `primitiveUnits`, `kernelUnitLength`, and `filterRes`; create a budgeted alpha-height resampling surface; run normative Sobel tables on that grid; map normals/results back to destination pixels; account for allocation failure and cleanup; compare canonical affine fixtures with an independent renderer.
- **Normative reference:** https://www.w3.org/TR/SVG11/filters.html#feDiffuseLighting (implicit pixel grid, resampling, and Sobel tables).


#### L8 design checkpoint — coordinate contract (2026-12-20)

The existing live filter invocation already exposes the two mappings needed for the design:

- `primitiveUnitsTransform` maps primitive-unit coordinates to device coordinates.
- `svgFilterRasterMatrix(rasterSpace, primitiveUnitsTransform)` composes the active filterRes device-to-raster mapping with that transform. Its result is the primitive-unit-to-current-filter-raster matrix used by the current lighting dispatch.

The replacement lighting sampler must not infer implicit-grid edge classes from `src.Bounds()`. Define a separate kernel-grid coordinate space:

1. Let `P` be primitive-unit-to-device and `Q` be device-to-active-filter-raster. The existing `R = Q·P` maps primitive-unit coordinates to the current filter raster.
2. Define kernel lattice coordinates in primitive units with spacing `kernelUnitX` and `kernelUnitY`. The lattice origin and pixel-center convention must be derived from the SVG filter-effects coordinate system, not copied from the current raster's origin.
3. Resample the alpha height input from the active filter raster onto this lattice. The lattice's finite working extent must cover the filter region after inverse mapping through `P`; a conservative rectangular envelope may be used for allocation, while samples outside the actual region remain transparent.
4. Classify interior/edge/corner positions against the lattice extent and apply the normative SVG 1.1 Sobel table there.
5. Resample the resulting normal/lighting field back to the active filter raster before primitive-region clipping and final filterRes-to-device composition.

Important coordinate distinction: `kernelUnitLength` spacing is in primitive units, while `filterRes` controls the active intermediate raster density. Treating either as a replacement for the other is incorrect. Do not assume that the current direct transformed-tap method is equivalent for fractional, rotated, reflected, or sheared mappings.

**Still unresolved before implementation:** exact lattice-origin/pixel-center alignment at fractional filter-region origins; how the specification's implicit grid behaves when a transformed filter region is a parallelogram; whether edge tables are applied at the clipped filter-region boundary or the finite resampled input's actual support; and reference-renderer interpolation behavior. Resolve these with targeted fixtures before committing to a production sampler.


#### L8 design checkpoint — implicit default spacing (2026-12-20)

- Current parser initializes `kernelUnitX` and `kernelUnitY` to primitive-unit values `1, 1` when the attribute is absent.
- SVG 1.1 §15.13 explicitly says that when `kernelUnitLength` is absent, the default is one pixel in the offscreen bitmap (a pixel-based coordinate system). SVG 1.1 §15.14 applies the same implicit-grid/resample principle to diffuse lighting and says the Sobel deltas are determined by the explicit or implicit `kernelUnitLength`.
- Consequently, an explicit `filterRes` can make the omitted-attribute default differ from one primitive unit. The parser cannot resolve this correctly by itself: the default depends on the active filter raster mapping and must be resolved at invocation time.
- Add an explicit `kernelUnitLengthSpecified` bit (or equivalent optional representation) to preserve whether the author supplied the attribute. At lighting dispatch, resolve the omitted case against the current offscreen raster pixel grid; do not overload `1,1` to mean both “one primitive unit” and “one raster pixel”.
- Under rotated/sheared/non-uniform mappings, a raster-pixel-aligned default grid cannot generally be represented by merely changing two scalar kernel spacings while retaining the primitive-unit transform. The sampling grid and normal-coordinate transform must be modeled separately.
- **Status:** discrepancy identified; production correction 0%; tests and runtime verification 0%.


#### L8 correction — distinguish Lighting from ConvolveMatrix defaults (2026-12-20)

A specification wording correction is required: the exact “default is one pixel in the offscreen bitmap” wording belongs to SVG 1.1 §15.13 feConvolveMatrix. It must not be transferred verbatim to §15.14 feDiffuseLighting / feSpecularLighting. Lighting says omitted dx/dy deltas should be very small relative to the sample position and notes that some implementations may use one pixel in the intermediate offscreen bitmap. This is an implementation possibility, not a universal normative mandate to set primitive-unit spacing to exactly 1 or to always allocate a one-pixel lattice.

The implementation change in this phase is deliberately narrower: preserve whether each axis has a positive explicit kernelUnitLength value. Invocation-time implicit spacing remains unresolved and must be chosen from the Lighting §15.14 model plus the active filter raster, not inferred from the ConvolveMatrix default sentence.


#### L8 correction — non-positive kernelUnitLength is an error (2026-12-20)

SVG 1.1 Second Edition §15.14 explicitly states that a negative or zero Lighting kernelUnitLength value is an error. The previous parser fallback to 1 for zero/negative components was non-conforming and has been removed. This is distinct from an omitted attribute: omission retains implicit sampling state, while any supplied non-positive component is rejected. The same rule applies to diffuse and specular lighting. Do not carry the feConvolveMatrix behavior or generic fallback assumptions into Lighting.


## L9 — Normative kernelUnitLength validation reconciliation (2026-12-20)

- Keep the SVG 1.1 Second Edition Lighting rule separate from the `feConvolveMatrix` rule: for `feDiffuseLighting` and `feSpecularLighting`, a supplied zero or negative `kernelUnitLength` is an error. The older L2190 coverage note that claimed fallback is superseded.
- Omission is not an invalid value: it retains the implicit `dx/dy` sampling behavior described by §15.14. The implementation must not silently conflate omission with a supplied non-positive number.
- Parser implementation currently records whether positive explicit values were supplied and rejects non-positive components. This is source-level status only until focused Go tests and CI execute.
- **Status:** normative interpretation reconciled; parser runtime verification pending; implicit-grid coordinate/resampling algorithm remains open; production affine sampler 0%; independent renderer acceptance 0%.


## L10 — Parser-to-renderer sampling-state audit (2026-12-20)

A fresh call-chain audit found that the L2230 parser-state change is not yet consumed by raster execution:

- `parseSVGFilterLighting` sets `kernelUnitXSpecified` / `kernelUnitYSpecified` for explicit positive values and leaves them false when the attribute is omitted.
- The current diffuse/specular raster entry points still receive numeric `kernelUnitX` / `kernelUnitY` values and pass them directly to `svgFilterSurfaceNormalForTransform`.
- The renderer does not branch on the `Specified` flags or resolve an omitted delta from the active filter-raster mapping. The parser's legacy numeric placeholders (`1,1`) therefore still reach the direct sampler when the attribute is omitted.
- This means the parser metadata is preserved but not yet behaviorally effective. It is not valid to count L2230 as completion of implicit-grid semantics.

### Required implementation sequence

1. Change the internal lighting sampling representation so an omitted delta cannot masquerade as an explicit primitive-unit value. Preserve explicit positive X/Y values independently.
2. At filter invocation, construct the sampling-lattice transform from the primitive-unit-to-device mapping and the active filter-raster mapping. Keep the lattice coordinate system separate from the light-coordinate transform and the output raster.
3. Resample source alpha onto the lattice with bounded allocation and transparent samples outside the valid filter input support.
4. Apply the SVG 1.1 §15.14 Sobel support tables in lattice coordinates, including lattice-edge and corner classification.
5. Transform the resulting height gradients/normals with the mathematically appropriate inverse-transpose mapping, then resample the lighting field back to the active filter raster.
6. Add grouped regressions in the existing `filter_test.go` for omitted versus explicit kernel lengths, non-zero and fractional region origins, filterRes changes, anisotropic scale, quarter-turn rotation, reflection, shear, and transparent input boundaries.
7. Execute focused tests, the full suite, vet and race checks; compare canonical fixtures with an independent renderer before accepting the phase.

**Status:** parser flags present; renderer consumption 0%; implicit lattice implementation 0%; runtime tests unverified; independent-renderer acceptance 0%. Do not advance the Lighting conformance percentage based on parser-only metadata.


## L11 — Consume implicit Lighting sampling state (2026-12-20)

- Added `svgFilterLightingKernelUnits`: omitted X/Y intervals resolve independently to one active filter-raster-pixel step along the corresponding transformed primitive-unit basis vector. This uses the SVG 1.1 §15.14 implementation latitude that an implementation may use an offscreen pixel as its implicit sampling interval.
- Explicit positive `kernelUnitLength` values remain unchanged in primitive units; omitted X and Y axes are resolved independently, including under nonuniform scale, rotation, reflection, and shear.
- Both diffuse and specular raster paths now call the resolver before sampling, so the parser's `Specified` flags affect actual rendering instead of leaving the legacy `1,1` placeholders active.
- Added grouped tests to the existing `filter_test.go` for identity, nonuniform scale, rotated basis, shear, reflection, and explicit-value preservation.
- **Scope limitation:** this does not yet implement a distinct intermediate implicit sampling lattice, rasterize/resample the input height map onto that lattice, or resample the Lighting result back. The current Sobel stencil still runs on the destination raster. Lattice origin, pixel-center alignment, affine parallelogram support, and edge/corner semantics remain open. This is a bounded implementation step, not full §15.14 conformance.
- **Status:** parser state consumed by both renderers; focused tests added but not executed in this environment; implicit interval resolution implemented; intermediate lattice/resampling 0%; independent renderer acceptance 0%.


## L12 — Renderer-level implicit interval parity regressions (2026-12-20)

- Added a shared table-driven renderer regression in the existing `filter_test.go`: for both diffuse and specular Lighting, render once with omitted `kernelUnitLength` and once with the equivalent explicit primitive-unit intervals under non-uniform scale; compare every output channel.
- This closes a test gap in L11: tests now exercise both production renderer entry points rather than only the interval resolver helper.
- The test is committed but has not yet been executed locally or by a completed CI run. No passing status is claimed.
- **Status:** helper tests added; both renderer paths wired; renderer-level parity regression added; runtime evidence pending; intermediate implicit lattice/resampling still not implemented.


## L13 — filterRes-aware implicit Lighting interval regression (2026-12-20)

- Added a regression using a non-zero filter-region origin, non-square filterRes dimensions, and a rotated/sheared primitive-unit transform. The test composes the same `svgFilterRasterMatrix` used by the production Lighting dispatch and verifies omitted X/Y intervals are derived from the resulting raster-space basis vectors.
- The same test verifies explicitly supplied kernelUnitLength values remain primitive-unit values and are not rewritten by filterRes mapping.
- This is a transform-wiring regression only. It does not claim that the renderer has an independent intermediate Sobel lattice or correct arbitrary affine lattice-edge classification.
- **Status:** filterRes mapping regression added to the existing `filter_test.go`; execution pending; independent lattice and resampling remain outstanding.


## L14 — Renderer parity under composed filterRes affine mapping (2026-12-20)

- Strengthened the shared Diffuse/Specular renderer parity regression to use a non-square filterRes raster space composed with a non-axis-aligned primitive-unit transform via the production `svgFilterRasterMatrix` helper.
- The test derives the explicit comparison intervals through `svgFilterLightingKernelUnits`, then verifies both renderer entry points produce byte-identical RGBA output for omitted versus equivalent explicit intervals under the composed transform.
- This proves renderer wiring for the composed affine/filterRes matrix, not conformance of the full intermediate implicit lattice. Independent lattice origin, transformed boundary support, input resampling, and output resampling remain open.
- **Status:** regression strengthened in existing `filter_test.go`; execution pending.


## L15 — Affine Lighting sampling-lattice geometry (2026-12-20)

- Added an explicit lattice geometry descriptor with raster-to-lattice and lattice-to-raster affine mappings.
- The lattice basis follows the transformed primitive X/Y kernel vectors; the first lattice pixel center is anchored to the first source-raster pixel center. This preserves rotated, sheared, reflected, and anisotropically scaled bases.
- The lattice bounds are computed by inverse-mapping all four source-raster rectangle corners and outward-rounding. Non-finite, singular, integer-overflow, empty, and over-budget geometry is rejected before any image allocation.
- Added grouped tests for center anchoring, affine round trips, rotation/shear, reflection, nonuniform scale, invalid transforms, and temporary pixel-budget rejection.
- **Status:** geometry foundation and tests added; not yet wired into Lighting rendering. Input resampling, lattice Sobel, and output resampling remain outstanding; test execution pending.


## L16 — Affine alpha height-map resampling (2026-12-20)

- Added `resampleSVGFilterLightingHeightMap`: each lattice pixel center is mapped back through the affine lattice transform and samples source alpha using the existing transparent-black bilinear sampler.
- The destination stores alpha-only height data (RGB is zero), preserving non-zero source origins and rotated/sheared sampling geometry.
- Added grouped tests for affine pixel-center sampling and invalid/nil/mismatched surfaces.
- **Status:** resampling primitive and tests added, but it is not yet wired into Diffuse/Specular renderers. The independent-lattice Sobel and output-resampling stages remain incomplete; execution pending.


## L17 — Sobel normals on the affine Lighting lattice (2026-12-20)

- Added a lattice-normal path that evaluates the existing normative Sobel kernel in lattice pixel coordinates, so interior/edge/corner selection follows the independent lattice bounds.
- The lattice-space gradient is transformed into raster/device space using the inverse transpose of the lattice-to-raster affine basis. Sampling offsets and normal transformation are deliberately separated.
- Added tests proving identity-lattice parity with the existing normal implementation and checking finite normalized normals for an affine rotated/sheared lattice, plus invalid geometry rejection.
- **Status:** lattice normal primitive and tests added, not yet wired into Diffuse/Specular renderers. The lighting evaluation/output resampling stages remain incomplete; tests pending.


## L18 — Lighting result resampling from affine lattice (2026-12-20)

- Added a destination resampler that maps raster pixel centers into lattice coordinates and bilinearly samples all four premultiplied RGBA channels.
- Samples outside the lattice use transparent black. The helper validates matching raster/lattice bounds and finite mappings.
- Added grouped tests for identity pixel-exact round trips, affine resampling with premultiplied-alpha invariants, and invalid input rejection.
- **Status:** output-resampling primitive and tests added. The independent-lattice path is still not integrated into either renderer; light geometry/coordinates must be mapped consistently before renderer integration. Tests pending.


## L21 — Reconcile affine lattice helpers with renderer integration (2026-12-20)

- The repository contains lattice geometry, alpha-height resampling, lattice-space Sobel normal, and output-resampling helper functions, with grouped source regressions in `filter_test.go`.
- These helper functions are **not yet proven to be wired into the production Diffuse/Specular renderer path**. L15–L18's statements that renderer integration remains outstanding are still the controlling status; helper presence alone is not completed implicit-grid conformance.
- Next implementation task: trace the common lighting dispatch and integrate a single bounded lattice lifecycle for both diffuse and specular rendering, including transformed light/surface coordinates and correct temporary-surface accounting. Preserve transactional destination behavior on every failure path. Add end-to-end Render regressions in `filter_test.go` for filterRes, rotation, shear, reflection, anisotropic kernel intervals, non-zero origins, and clipping.
- **Status:** helper primitives implemented; production integration, execution, and independent-renderer acceptance open.


## L22 — CI queue and verification gate (2026-12-20)

- Inspected the latest main-branch Actions runs for commits `a756ae23`, `adeb6f76`, and `9262255e`. Each currently reports its `test` job as `queued`, with no execution steps recorded and no runner assigned.
- This is an infrastructure queue state, not a passing or failing test result. No compile/test failure is currently exposed to fix, and the repository must not be marked runtime-verified on this evidence.
- The local execution environment for this continuation does not contain a checked-out repository, so Go tests cannot be run locally here.
- **Status:** CI observation complete; runtime verification blocked pending runner execution. Once a run starts, inspect every failed step/log before changing source.


## L23 — Keep main CI focused on the newest revision (2026-12-20)

- The workflow audit found repeated `main` push runs accumulating in `queued`, with no jobs started. The workflow had no concurrency policy, so every documentation-only or implementation commit retained an independent queued run.
- Added workflow-level concurrency keyed by workflow and ref, with `cancel-in-progress: true`. This keeps the newest `main` revision as the active verification target and cancels superseded queued/running runs on that same ref; pull-request refs remain isolated by their own ref key.
- Re-audited Lighting helper boundaries: lattice height-map generation currently samples source alpha at affine lattice pixel centers; lattice normals operate in lattice coordinates and transform normals back; output resampling maps raster centers into the lattice. Production renderers still calculate light vectors and surface positions in raster coordinates. Integration must therefore map point/spot light XY and sample positions into lattice coordinates consistently, transform distant-light directions correctly, and keep spot-cone evaluation in the same coordinate frame. A blind helper call would mix coordinate systems and silently corrupt lighting.
- **Status:** CI supersession policy implemented; Lighting renderer integration remains open pending a coordinate-frame-safe design and end-to-end regressions. No renderer source change is claimed in this step.

 
## L24 — Make Lighting lattice resampling failure-atomic (2026-12-20)

- Found a concrete edge case: finite affine coefficients can overflow when evaluated at later raster/lattice pixel centers. The previous resamplers detected that overflow inside their write loops, so a late invalid coordinate could return an error after earlier destination pixels had already been modified.
- Updated both height-map and output resamplers to preflight all mapped coordinates before the first destination write.
- Added one consolidated `filter_test.go` regression covering late-coordinate overflow and byte-for-byte destination preservation for both resampling directions.
- **Status:** implementation and regression source committed; Go execution, full suite, vet, race, and independent-renderer checks remain pending. This closes only the partial-write failure mode, not full Lighting renderer integration.


## L25 — Verify affine lattice normals return to device coordinates (2026-12-20)

- Confirmed the lattice-normal helper computes Sobel derivatives in lattice pixel coordinates and applies the inverse-transpose lattice basis, returning a device/raster-space unit normal.
- Added a consolidated `filter_test.go` analytic plane regression using an offset-origin source, affine rotation/shear, anisotropic kernel spacing, and non-zero surfaceScale. It compares the lattice normal with the expected raster-space plane normal, rather than merely checking finiteness or unit length.
- This establishes the coordinate contract needed for a safe renderer integration: lattice sampling may be used for height/normal generation, while point/spot positions and distant-light vectors must remain in the same device frame as the returned normal. Surface XY positions for lattice pixels must be mapped through `latticeToRaster` before evaluating positional lights.
- **Status:** regression source committed; execution remains pending. Full Diffuse/Specular lifecycle integration remains open.


## L26 — Centralize lattice surface positions in device coordinates (2026-12-20)

- Added `svgFilterLightingLatticeSurfacePoint`, a shared primitive that maps a lattice pixel center through `latticeToRaster` and combines its device-space XY position with the alpha-derived surface height.
- The helper rejects mismatched/empty height maps, out-of-bounds lattice coordinates, non-finite surface scales, and non-finite mapped positions before returning a point. This makes the positional-light coordinate contract executable rather than leaving each renderer to reconstruct it independently.
- Added consolidated `filter_test.go` regressions for affine mapping with offset raster origin and anisotropic lattice spacing, expected alpha-derived Z, and invalid/overflow inputs.
- **Status:** shared surface-point primitive and regression source committed. Diffuse/Specular renderers have not yet been switched to the lattice; execution and independent-renderer acceptance remain pending.


## L27 — Move SpotLight cone sampling onto the affine lattice (2026-12-20)

- Added `svgFilterSpotLightLatticePixelFactor`. It performs the existing center-sample path when no limiting cone is present and preserves the 4×4 cone-edge coverage estimate when a cone is specified.
- For cone sub-samples, alpha-height lookup remains in lattice pixel coordinates, while each sub-sample's XY position is transformed through `latticeToRaster` before evaluating the SpotLight axis, target, and cone. This avoids comparing lattice-local positions against device-space light coordinates.
- Added consolidated tests for identity-grid equivalence with the raster implementation (both cone and no-cone paths), affine subpixel device-space mapping, and invalid/overflow geometry.
- **Status:** lattice-aware SpotLight factor helper and regression source committed. Production Diffuse/Specular renderers still call the raster helper; switching renderer allocation, normal sampling, surface points, and SpotLight calls as one budget-safe integration remains open. Test execution and independent-renderer acceptance remain pending.


## L28 — Route production Diffuse/Specular Lighting through the affine lattice (2026-12-20)

- Added a shared production lattice renderer used by both `feDiffuseLighting` and `feSpecularLighting`. It builds the alpha height map, evaluates lattice Sobel normals and device-space surface positions, applies distant/point/spot lighting, and resamples the completed lattice result into the primitive raster.
- Updated the production filter dispatch to allocate the height map and lattice output through the shared temporary-surface budget. The lattice bounds are validated before allocation; both scratch surfaces are released by the primitive-local cleanup stack on success and failure.
- SpotLight cone coverage now uses the lattice-aware subpixel sampler in the production path. Diffuse output alpha is explicitly restored to opaque after interpolation; Specular output remains premultiplied.
- Added consolidated regressions comparing both production lattice renderers with the legacy raster renderers on an identity grid for distant, point, and SpotLight sources, plus affine-grid diffuse opacity coverage.
- **Status:** production dispatch now uses the affine lattice for both Lighting primitives; source regressions are committed. CI execution is queued/cancelled by same-ref concurrency as newer commits arrive; local Go test/vet/race and independent-renderer validation have not been run. SVG protocol coverage is not yet 100%; subregion, filterRes, memory-pressure, edge behavior, and independent reference-renderer comparisons remain to be validated.


## L29 — filterRes and temporary-budget regression coverage (2026-12-20)

- Added an end-to-end public-renderer regression for both Diffuse and Specular Lighting with anisotropic `filterRes="40 24"`, an affine shear, and a constrained primitive subregion. The test checks non-empty varying output, primitive-region clipping, and opaque Diffuse alpha.
- Added direct filter-invocation budget-failure regressions for both lattice scratch allocations: height-map allocation after the primitive output surface, and lattice-output allocation after the height map. Both assert that the temporary-pixel reservation returns to its initial value on failure.
- **Status:** regression source committed; test execution remains pending because the current Actions runner has not started and no local Go runtime test has been run. These tests exercise the new production dispatch, but their pass status is not yet known.


## L30 — Reconcile Lighting implementation with current CI evidence (2026-12-20)

- Reconciled the plan against current `main` HEAD `2e4292a98f58aa1cdf6127517ba9616a33b8aa58`. Production Diffuse/Specular dispatch uses the shared affine lattice renderer; the latest consolidated regressions cover anisotropic `filterRes`, affine shear, restricted primitive subregions, both scratch-allocation failure points, and temporary-pixel budget rollback.
- Latest Actions run #17560 (`50523003661`) remains queued with no runner assigned and no test steps. Superseded same-ref runs being cancelled is expected from the concurrency policy, not evidence of failure.
- Verified the current `go.mod` module path is `github.com/jilieryuyi/go-svg`; do not repeat the historical CLI import-path diagnosis unless a current job log reproduces it.
- **Status:** source implementation 100%; regression source authoring 100%; formatting/compile/runtime, full suite, vet, race, and independent-renderer acceptance remain unverified (0% verified). SVG Lighting acceptance remains open.
- **Next action:** prioritize obtaining an actual CI execution and fixing any reproduced failure. After runtime verification, add/execute focused cases for non-zero and negative raster origins, degenerate/extreme affine transforms, clipping/resampling boundaries, and compare canonical fixtures with an independent SVG renderer. Keep all related Lighting tests consolidated in `filter_test.go`.


## L31 — Negative raster-origin production regression (2026-12-20)

- Added a consolidated production-path regression in `filter_test.go` for both Diffuse and Specular Lighting with raster bounds beginning at negative X/Y coordinates, an affine transform including translation/shear, and Distant/Point/Spot light sources.
- The test checks non-empty output, Diffuse's opaque-alpha contract, and Specular's premultiplied-channel invariant. It exercises the production lattice renderer rather than only its coordinate helpers.
- **Status:** regression source committed at `2618cb994245308949e88f333ddc2a7e70f76475`; not yet executed. This closes a test-inventory gap only; it does not establish runtime correctness or renderer parity.
- **Next:** obtain a non-cancelled Actions execution; then add or refine clipping/resampling boundary and extreme-transform coverage based on actual test results.



## L32 — Consolidate resampling preflight regressions (2026-12-20)

- Review found that the existing `TestSVGFilterLightingResamplersPreflightCoordinatesBeforeWriting` already exercises both height-map and output resampling late-coordinate overflow, including byte-for-byte destination preservation.
- Removed two later-added duplicate tests rather than expanding the suite with redundant cases. The original consolidated test remains the single source of coverage for both paths.
- **Status:** test inventory consolidated; execution still pending CI. No passing claim is made.
- **Next:** obtain an actual Actions runner execution, then focus new tests on distinct clipping/interpolation behavior rather than repeating preflight coverage.


## L34 — Preserve queued CI runs and test transparent lattice-edge interpolation (2026-12-20)

- Changed workflow concurrency to `cancel-in-progress: false`. Pushes to the same ref will no longer cancel an in-progress or queued validation run merely because a later commit arrives.
- Added a focused resampling edge regression to the existing `filter_test.go`: a quarter-pixel lattice offset samples against transparent black at the left edge and verifies exact premultiplied RGBA interpolation.
- **Status:** workflow and regression source committed; CI execution pending. This change prevents self-cancellation but cannot guarantee runner availability.
- **Next:** confirm the new run reaches test steps; then address any actual failures before expanding SVG Filter Effects coverage.


## L35 — CI runner availability and Lighting verification checkpoint (2026-12-20)

- Rechecked the current `main` head `35801d1a110ae3d48c0c8e0885d5e2882b2f92b9` and confirmed `main` is the only branch.
- Actions run #17569 (`50523932551`), for the current head, remains `pending` with no job records. Run #17568 (`50523734317`) also remains `pending`; no test or vet steps have executed. Earlier runs #17567 and older are cancelled and must not be interpreted as test failures.
- Re-audited the production Lighting path: both Diffuse and Specular dispatch use the affine lattice renderer; height-map and output resamplers preflight coordinates before writes; the lattice normal and surface-point helpers use the device-space coordinate bridge; SpotLight cone coverage uses lattice-aware sampling.
- Re-audited the consolidated `filter_test.go` inventory. It already includes cases for negative raster origins, anisotropic `filterRes`, primitive subregions, transparent-black edge interpolation, singleton dimensions, near-singular/extreme finite transforms, color interpolation, all light-source kinds, and scratch-budget rollback. No additional test was added because the next valuable acceptance step is execution and independent-renderer comparison, not another source-only assertion.
- **Status:** implementation and regression source are present; runtime, vet, race, and independent-renderer parity remain unverified. SVG protocol coverage is not 100%.
- **Next:** obtain a runner-backed CI result; inspect test and vet logs; fix reproduced failures. Then compare canonical Diffuse/Specular fixtures against an independent SVG renderer before closing the Lighting protocol slice.


## L36 — Lighting kernelUnitLength edition audit (2026-12-20)

- Reconciled the Lighting parser and tests against two distinct normative profiles. SVG 1.1 §15.14 treats non-positive `kernelUnitLength` as an error; Filter Effects Module Level 1 §9.10 specifies fallback to the default interval.
- Current parser and grouped `filter_test.go` rejection cases implement the SVG 1.1 baseline. Kept this behavior and corrected the earlier L2190 matrix note; no profile switch is silently inferred from the document.
- **Status:** source/profile consistency restored; runtime execution and renderer parity remain pending.


## L37 — Restore manually triggerable CI verification (2026-12-20)

- Re-audited .github/workflows/go.yml: the workflow already has same-ref concurrency with cancel-in-progress=false, Go test and vet steps, and diagnostic artifact upload. No workflow syntax or test-command defect is evidenced by the available run records.
- The GitHub Actions API continues to report recent push runs as pending/cancelled with no job records. This is runner/queue availability evidence only; it is not a source test failure. With concurrency enabled, only one run may be pending for a concurrency group; a newer pending run can supersede an older pending run even when cancel-in-progress is false. Avoid producing multiple documentation-only commits while waiting for the runner.
- Added workflow_dispatch so a maintainer can manually start the same Go test/vet workflow after queue availability recovers. Kept the existing test and vet commands, permissions, and concurrency behavior unchanged; added a 30-minute job timeout in the follow-up CI correction.
- **Status:** manual trigger and timeout guard authored; this commit's Actions run must still be inspected. No Go test/vet pass is claimed. Lighting runtime and independent-renderer acceptance remain open.


## L38 — Reconcile affine kernel-lattice production integration (2026-12-20)

- Re-audited the current production dispatch in `filter.go`: both `feDiffuseLighting` and `feSpecularLighting` allocate budget-accounted lattice height/output surfaces, construct `svgFilterLightingSamplingLattice`, and call the shared `renderSVGFilterLightingLatticeInternal` path.
- Confirmed `filter_lighting_geometry.go` contains the affine lattice transform, raster-to-lattice and lattice-to-raster mappings, source-alpha resampling, lattice Sobel normal transform, device-space surface point mapping, and output resampling. `filter_lighting_render.go` routes Distant/Point/Spot lighting through that lattice, including lattice-aware SpotLight cone sampling.
- This corrects stale earlier plan statements that production Diffuse/Specular renderers had not yet switched to the lattice. The L8 resample → Sobel → resample-back architecture is now present in production source; it is not still wholly unimplemented.
- Existing consolidated `filter_test.go` inventory already covers identity-grid comparison against legacy raster helpers, affine shear/rotation and anisotropic kernel spacing, negative raster origins, filterRes, primitive subregions, transparent-edge interpolation, late-coordinate failure atomicity, SpotLight sub-sampling, and scratch-budget rollback. No duplicate test was added.
- Remaining questions are acceptance questions, not reasons to repeat source-only coverage: actual SVG 1.1 pixel-grid/origin semantics for omitted `kernelUnitLength`; boundary support and edge/corner behavior under affine transforms; interpolation quality and renderer parity; and execution of the complete test inventory.
- Current Actions run #17709 (ID `50532375779`) for main HEAD `3018ef858e7ca5ace052fa5023f664ac033ff60e` is Pending with zero jobs exposed. No test or vet step has started and no failure log exists. This is not a pass or a source failure.
- **Status:** affine lattice production integration present; grouped regression authoring present; formatting/compile/runtime/full suite/vet/race/independent-renderer comparison/acceptance remain unverified. Do not mark Lighting or global SVG protocol coverage complete.
- **Next:** first obtain runner-backed Go execution. Then resolve the omitted-kernel-unit default and compare canonical diffuse/specular fixtures against an independent renderer. Add only genuinely missing edge cases discovered by that evidence, keeping them in `filter_test.go`.


## L39 — SVG 1.1 implicit sampling-grid contract and acceptance probes (2026-12-20)

- Normative wording: SVG 1.1 Second Edition §15.14 says that when `kernelUnitLength` is omitted, `dx` and `dy` should be very small relative to the sample position; an implementation may in some cases use one pixel in the intermediate offscreen bitmap. The text does not prescribe one universal affine lattice origin or phase for that implementation choice.
- The same section describes an implicit pixel grid for `kernelUnitLength` in combination with the filter coordinate system and says the input is rescaled when that grid does not match `filterRes`; the 3×3 filters then run on the resampled image and the result is resampled back. High-quality interpolation is recommended, with bilinear and bicubic given as examples rather than a single mandatory algorithm.
- Current omitted-unit resolver computes primitive-axis intervals whose transformed basis vectors have one active-raster-pixel magnitude; the lattice is anchored at the first input raster pixel center. This is one concrete implementation strategy, not a uniquely mandated SVG 1.1 interpretation for every shear, reflection, rotation, and fractional translation.
- Existing `filter_test.go` tests cover resolver arithmetic and affine lattice round trips, but do not replace cross-renderer evidence for grid origin, phase, fractional translation, shear, and transformed edge/corner treatment.
- **Status:** normative wording refined; current implementation remains a candidate approximation pending runtime and independent-renderer comparison. Keep Lighting acceptance open.


### Normative distinction — spotlight focus exponent vs. specular exponent (2026-12-21)

- Rechecked SVG 1.1 Second Edition §15.8.4 and §15.22. The feSpotLight child attribute specularExponent controls spotlight focus and defaults to 1; §15.8.4 gives no numeric range. It must not inherit the separate 1–128 range defined for the feSpecularLighting primitive's own specularExponent in §15.22.
- The current parser keeps these values separate: the lighting primitive exponent is constrained to [1,128], while the spot-light focus exponent accepts any finite SVG number. The geometry path saturates extreme negative-exponent results to a finite bound rather than allowing overflow.
- Existing grouped regressions in filter_test.go cover unrestricted finite spotlight exponents (TestSVGFilterSpotLightFactorUsesUnrestrictedFiniteExponent), zero/negative power edge cases, and end-to-end negative-exponent overflow protection (TestSVGFilterLightingNegativeSpotExponentSaturatesWithoutOverflow).
- This is a normative clarification and regression-inventory confirmation; no implementation change is warranted. Tests remain unexecuted until exact-source CI is available.


## L40 — SVG 1.1 limitingConeAngle number grammar (2026-12-23)

- Corrected the former 0–180 restriction: SVG 1.1 §15.8.4 declares `limitingConeAngle` as `<number>` without a numeric interval.
- Parser accepts all finite SVG numbers; runtime validates finiteness and reduces modulo 360 before radians conversion.
- Grouped tests in `filter_test.go` cover negative, >180, periodic, extreme finite and non-finite values.
- Commits: `ac19906`, `6c0f84a`, `b4ada16`.
- Runtime validation and independent-renderer parity remain pending; do not mark Lighting accepted yet. CI ignored.
