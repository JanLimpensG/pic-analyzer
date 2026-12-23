# Desktop Interface Contract: Interactive Pie Charts

The frontend and Go backend communicate through the existing local Wails bindings. This is
not a remote API. Photo files, metadata, analysis results, and issues are not uploaded.

## Folder Selection and Analysis

- `SelectFolder()` returns the selected path or cancellation; cancellation retains the
  current result and selections. Surface picker errors.
- `AnalyzeFolder(path)` returns the selected path, status, inspected count, issues, and
  eight distributions described in [data-model.md](../data-model.md).
- Reject a selected path or descendant that cannot be read locally without network access.
  Reject an unavailable selected root with a visible error; report inaccessible descendants
  as issues when analysis can continue. Do not fetch cloud-only files.
- Preserve the current result while analysis is pending or fails. A successful result replaces
  it and clears all chart selections, even if the same path was selected again.
- Preserve existing Fujifilm eligibility, skipped-file reporting, and empty collection state.

## Pie Charts

- Render one chart per distribution. Each positive-count category has one proportional slice
  and a readable legend entry; zero-count categories have neither. Include Unknown only when
  `unknownCount > 0`, with percentage calculated from `denominator`.
- On pointer hover or legend focus with no pinned selection, show the label, image count,
  and percentage. Clicking a slice or legend entry, or pressing Enter or Space on a focused
  legend entry, toggles persistent emphasis; selecting another category replaces it.
- Provide keyboard-accessible legend controls and a readable text breakdown, including when
  categories overflow the available space. The separate table may show Unknown with count
  zero; the pie legend must not.
- When all inspected images are unknown, show a 100% Unknown slice and a no-known-values
  message. When no images are inspectable, show the collection empty state instead of pies.
- Chart interaction changes display state only; counts, selected images, and photo contents
  remain unchanged.

## Runtime Boundaries

- Do not create, modify, move, rename, or delete photo files, change embedded metadata, or
  intentionally modify other user data. WebView2's local app-owned profile and
  OS-maintained access-time changes are permitted.
- The application and components it uses must not initiate external network communications,
  upload or download files or data, fetch external resources, send telemetry, or check for
  updates. This restriction applies even when connectivity is available.
- If a local runtime or tool is unavailable, report the failure without downloading it.
  Blocked network attempts still violate the offline contract.
