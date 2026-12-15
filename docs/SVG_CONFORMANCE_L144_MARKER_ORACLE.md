# SVG conformance — L144 marker Pattern transform oracle

Date: 2026-12-15

## Increment

Added `pattern_marker_context_noncommuting_transform_oracle_test.go`.

The fixture samples pixel `(0,0)`, outside the host rectangle and inside its auto-oriented marker, so the sample is marker-only. A narrow `userSpaceOnUse` Pattern stripe distinguishes the non-commuting transform orders:

- `scale(2 1) translate(.5 0)`: the sample maps to Pattern x=1.75 (modulo the 2-unit tile), so it must be transparent.
- `translate(.5 0) scale(2 1)`: the sample maps to Pattern x=0, so it must be opaque red.

This is an absolute spatial oracle; it does not rely only on equality between two potentially equally misplaced renders.

## Status and remaining acceptance work

**Regression-authored — unverified.** The test has been committed but has not been executed in this environment. Do not treat it as passing or as closing L144.

1. Run the focused marker oracle and the related Pattern/Marker tests.
2. Run `go test ./...` and `go vet ./...` locally when available.
3. Compare the exact pixel `(0,0)` with a named independent SVG renderer and record its version.
4. Add equivalent absolute marker-region samples for both disjoint host instances under `objectBoundingBox`, using geometric (stroke-excluded) host bounds.
5. Add the `context-stroke` counterpart and verify Pattern href inheritance, transform override/reset, mixed coordinate units, and per-instance isolation.

GitHub Actions/CI failures remain intentionally outside this acceptance gate for the current development pass. L144 stays **OPEN** until runtime execution and independent-renderer agreement are recorded.


## Context-stroke counterpart

Added `pattern_marker_context_stroke_noncommuting_transform_oracle_test.go`. It uses a marker whose triangle is filled by `context-stroke`, while the host path's stroke is painted by the href-derived Pattern. The same non-commuting transform pair is sampled at marker-only pixel `(0,0)`; the test expects transparent for scale-then-translate and opaque red for translate-then-scale.

This counterpart is also **regression-authored — unverified**. It must be run and compared with an independent renderer. Both marker tests currently use userSpaceOnUse; objectBoundingBox host-instance absolute samples remain a separate acceptance task.


## Follow-up execution queue

The next implementation increment should extend the absolute-coordinate oracle from the current single-host user-space fixture to the existing two-host objectBoundingBox fixture. Reuse the two disjoint host geometries already exercised by `pattern_marker_context_instance_bounds_render_test.go`, but assert independently selected marker-only pixels per host rather than scanning the whole image for any matching color. Include a transparent control pixel for each marker and both context paint channels. Keep the expected coordinates derived from each host's geometric (stroke-excluded) bounds and marker placement, not from raster output observed from this renderer.

Acceptance remains blocked on executing the focused tests and comparing exact samples with a named independent renderer. Do not infer a passing result from commit success.


## Per-host objectBoundingBox marker probes

Added `pattern_marker_context_object_bbox_per_host_oracle_test.go` with separate marker-only samples for the two disjoint host instances. The tests exercise both context-fill and context-stroke using an objectBoundingBox Pattern and assert opaque red at the two independently selected end-marker samples, rather than searching the full image for a color somewhere.

These coordinates are based on the fixture geometry and the end-marker triangle extending above each host's top endpoint. **Regression-authored — unverified**: the sample placement must be confirmed by running the focused tests and checking the same pixels in a named independent renderer. If either sample is not inside the marker-only region under the implementation's marker orientation, correct the fixture from the SVG geometry and independent renderer—not by weakening the assertion to whole-image color presence.


## Geometry audit: marker probe coordinates

The per-host pixel fixture now uses open paths and `orient="0"` explicitly. This removes ambiguity from closed-subpath marker placement and automatic tangent bisectors: each `marker-end` is at the final explicit path vertex and points along +x. The probe centers are below the host geometry and within the marker triangle.

A separate audit item remains for the earlier non-commuting-transform marker tests: those fixtures use closed paths with `orient="auto"`. SVG 2 defines marker-end at the final vertex of path data and automatic orientation at non-open-subpath vertices using the directions of adjacent segments. Therefore their assumed marker-only pixel at (0,0) must not be treated as geometrically established until recalculated against the exact path vertex, tangent bisector, marker viewport clipping, and pixel-center convention. Keep those tests marked unverified pending that audit and independent renderer comparison.


## Follow-up: marker-only samples outside host geometry

The multi-host fixture was tightened again after checking SVG's implicit close behavior for filled open subpaths and the marker viewport. The marker shape now sits wholly inside its 4×4 marker viewport (`refY="2"`, triangle coordinates `M0 0 L4 2 L0 4 Z`). Each open host path ends at the right edge of its filled/stroked geometry, and the asserted samples are outside the host geometry but inside the +x-oriented marker triangle. Additional alpha-zero control samples check pixels beyond the marker triangle/viewport.

This is still a regression test proposal, not a passing conformance result: execute the focused tests and compare the same sample coordinates with an independent SVG renderer before treating the oracle as accepted.


## Auto-orientation oracle geometry correction

The two non-commuting-transform marker tests have been rewritten to use an **open** two-vertex path, `M2 .5 L1 .5`, rather than a closed rectangle. The end vertex is therefore the open-subpath endpoint and its automatic orientation is unambiguously the incoming path direction (180°, toward -x). The marker viewport is explicitly 4×4, with `refY="2"` and a triangle centered on that reference line.

The tested pixel is the center of (0,0), at (0.5,0.5): it is 0.5 units behind the marker endpoint along its centerline. For context-stroke, the host stroke width is only 0.2 and has a butt endpoint, leaving that sample outside the host stroke. For context-fill, the two-point open path has no filled area beyond its coincident closing segment. In marker-local coordinates the sample is x=0.5; the inverse transform pair maps it to x=1.75 (transparent) versus x=0 (red), respectively. This removes the earlier closed-subpath tangent-bisector ambiguity and makes the pixel geometry analytically reproducible.

The revised tests remain **unverified** until focused Go tests execute and the exact sample is checked against an independent renderer. The W3C SVG 2 marker rules distinguish open-subpath endpoint orientation from the bisector rule used at other vertices; see the marker rendering section and vertex marker placement rules.


## Next implementation increment: marker orientation integration coverage

Added `marker_orientation_angle_units_render_test.go`. Existing unit tests exercised angle conversion in `parseMarkerAngle`, but did not assert that equivalent SVG angle syntaxes produce identical rendered Marker output. The new integration regression compares the full raster for unitless degrees, `deg`, `grad`, `rad`, and `turn` values that all represent 90 degrees.

Acceptance:
1. Execute the new focused test and the existing Marker orientation suite.
2. Confirm equivalent values yield byte-identical output.
3. Add independent-renderer checks for auto and auto-start-reverse placement, including closed and zero-length path segments.
4. Return to Pattern/Marker contextual paint oracles: execute the corrected non-commuting transform tests and multi-host objectBoundingBox tests, then record a named independent renderer and version.
5. Only close L144 when runtime results and independent-renderer comparisons are recorded; otherwise keep it open.

This is regression coverage, not a claim that the renderer or the new test currently passes. GitHub CI remains outside this development pass as requested.


## Next focused increment: start-marker reverse-orientation rendering

The angle-unit raster comparison is now present, but `auto-start-reverse` still needs an integration-level assertion independent of the orientation helper's unit tests. The next small increment will compare a start marker using `orient="auto-start-reverse"` against the equivalent explicit 180-degree orientation on a straight path whose initial tangent is +x.

Acceptance:
1. Both fixtures render without error.
2. Their complete RGBA rasters are identical.
3. The test exercises `marker-start` placement, not only `marker-end`.
4. Keep L144 open until the corrected contextual Pattern transform oracles and multi-host objectBoundingBox probes have been executed and checked against a named independent renderer/version.

This is a planned regression assertion, not a test result or a conformance claim.


## Next focused increment: marker reference-coordinate integration coverage

The implementation resolves SVG 2 marker reference coordinates through `markerReferenceCoordinate`, including the `left`/`top`, `center`, `right`/`bottom` keywords and percentages. Existing coverage needs a rendered-output comparison to ensure these values are interpreted in marker content coordinates (including when a viewBox is present), rather than merely testing the helper. Add equivalent-fixture raster comparisons for keyword, percentage, and numeric coordinates. Keep this separate from viewport-size percentages and preserve the L144 unverified status until tests execute and an independent renderer is checked.


## Next focused increment: reference coordinates with nontrivial viewBox mapping

The existing reference-coordinate raster test uses a 4×4 viewBox in a 4×4 marker viewport, so it does not distinguish content-coordinate reference resolution from viewport-coordinate resolution. Add an integration comparison with a non-square viewBox and the default `preserveAspectRatio` meet mapping. Compare keyword/percentage `refX` and `refY` against their numeric equivalents expressed in viewBox user units, while keeping marker geometry and the host endpoint fixed. This specifically checks that ref coordinates are applied in marker content space after viewBox mapping. The increment remains regression-authored until executed and checked with an independent renderer.
