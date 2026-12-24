# Desktop Interface Contract: Multi-Brand Photo Analysis

This is the existing local desktop interface, not a network API. It builds on the
[data model](../data-model.md).

## Selection and analysis

- `SelectFolder()` preserves existing results on cancellation or failure.
- `AnalyzeFolder(path)` returns the selected folder, completion status, inspected count,
  per-file issues, and nine distributions, including `cameraBrand`. Existing distribution
  fields and other chart kinds remain compatible.
- Discover the specified RAW types and JPEGs in the selected folder and accessible
  descendants. Do not follow folder links. Validate actual format and supported camera make;
  report JPEGs with missing/unsupported manufacturer, RAW type/make conflicts, unreadable
  files, and other supported existing issue types. One eligible file contributes once.
- A successful result replaces the previous collection and resets per-chart selection and
  sorting. A pending, cancelled, or failed analysis retains the old result and state.
- Lens manufacturer comes from lens information, not the camera manufacturer. A missing
  manufacturer is not fabricated; an existing model remains visible.

## Charts and tables

- The brand chart behaves like existing pies: proportional slices, keyboard-accessible legend,
  hover/focus details, click/keyboard pinning, and positive Unknown only. Pie interactions
  never filter or modify data.
- Every table starts with Share descending and alphabetical label tie-breaking. Value, Images,
  and Share are independently sortable in both directions. The active heading communicates
  its direction visually and through `aria-sort`; heading controls work with keyboard.
- Sort actual counts and unrounded percentages, including positive Unknown. Exclude a
  zero-count Unknown row. Sorting one table must not reorder the pie/legend, change its
  selection, change counts, or alter any other table's ordering.
- Keep simplified focal-length and shutter-speed labels and the existing exact numeric
  boundaries; keep the no-inspectable-images and all-unknown states.

## Safety and offline boundaries

- Read photos and metadata only; never modify, move, create, delete, or upload them. Local
  app-owned WebView2 profile files and OS-maintained access times are allowed.
- Introduce no network requests, uploads, downloads, services, or network dependencies.
  Existing runtime-wide offline compliance and the old isolated network-monitoring gate
  remain unverified; this contract does not claim that WebView2 makes no external attempts.
- Report a missing local metadata tool rather than downloading it. Do not access Sony/Nikon
  samples from outside sources; use local synthetic coverage until actual samples are provided.
