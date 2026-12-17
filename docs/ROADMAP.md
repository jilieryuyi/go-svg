[object Object]

## L715 — SVG transform default reference-box correction (2026-12-17)

The transform resolver now applies the SVG user-agent default transform origin relative to the active viewBox, including a non-zero viewBox origin, and uses view-box as the initial transform-box value. The resolver distinguishes CSS initial / unset from the SVG user-agent default and resolves inherited transform values in the ancestor's custom-property environment. Added a grouped regression to engine_viewport_test.go that checks nested viewport geometry and raster output.

This is source-level implementation only. Go tests and independent renderer comparison have not been run. Remaining work: root SVG transform ordering, referenced SVG/symbol viewport origin and dimension interactions, and clipPath/mask resource transform parity.
