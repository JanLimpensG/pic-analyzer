# Quickstart: Validate Chart Filtering

See [spec.md](./spec.md), [data-model.md](./data-model.md), and the
[desktop interface contract](./contracts/desktop-interface.md).

## Validation results (2026-12-25)

- The offline Go suite and frontend production build passed. The existing frontend
  large-bundle warning remains. One Go run overlapped the frontend build while Vite cleared
  `frontend/dist` and failed to embed it; the Go suite passed after the build finished.
- Go tests passed with `desktop,production,wv2runtime.error` build tags. Wails generated the
  bindings and built a separate temporary executable offline; it was not launched and was
  removed without replacing the existing packaged executable.
- A loopback-only browser with synthetic Wails responses passed checks for all nine charts,
  an actual pie-slice click, keyboard legend activation, Unknown, independent sorting,
  replacement against the full collection, both clear methods without a request, pending
  controls, filter errors, cancelled/failed analysis, and successful analysis reset. The
  automated apply/identify/clear sequence took 127 ms with synthetic local data; this is
  not a native performance measurement.
- The opt-in sample test passed on 42 local photos: 4 Sony ARW, 9 JPEG, 12 Olympus ORF,
  9 Fujifilm RAF, and 8 Panasonic RW2. It checked brand-filter counts and before/after
  path, content-hash, and modification-time snapshots. The first run exposed that the
  sample collection had gained Sony files; the test was updated to account for the actual
  supported formats before passing.
- Native desktop interaction, actual offline runtime behavior, and monitored absence of
  uploads or runtime writes were not verified. Browser mocks and photo hashes do not prove
  those properties. The user had previously declined Computer Use.

## Prerequisites

- Windows, existing Go 1.25, Node 22, installed frontend dependencies, Wails/WebView2, and
  local ExifTool for the optional photo walkthrough. Do not download dependencies or samples.
- For optional real-photo checks, use the user-authorized `G:\test-pics` locally without
  moving, modifying, deleting, or uploading photos or metadata.

## Automated checks

From the repository root with dependencies already cached:

```powershell
$env:GOPROXY = 'off'
$env:GOSUMDB = 'off'
$env:GOTOOLCHAIN = 'local'
$env:npm_config_offline = 'true'
$env:PIC_ANALYZER_TEST_FOLDER = ''
$go = Join-Path $env:USERPROFILE 'go\pkg\mod\golang.org\toolchain@v0.0.1-go1.25.0.windows-amd64\bin\go.exe'
& $go test ./...
npm --prefix frontend run build
```

Focused Go checks added during implementation must exercise selections from all nine charts,
exact ISO/focal/shutter boundaries, positive and zero Unknown, one-image subsets, equipment
label collisions and a known label `Unknown`, unrounded percentages and ordering. Verify
cross-chart replacement against the full collection; successful, cancelled, and failed
collection replacement; invalid/stale identities; and a metadata-reader spy proving no
additional photo reads occur during filtering or clearing.

## Interaction walkthrough

Using a deterministic local synthetic collection with known categories, exercise the UI
through a local browser harness or native app:

1. Select an ISO slice and confirm the source chart stays complete; every other chart, table,
   count, and percentage reflects only matching files. Confirm the visible matching/total
   counts and that Unknown appears only when positive.
2. Select a visible category from another chart and check that the new subset is selected
   across the original complete collection, not intersected with the first subset.
3. Activate a legend entry using keyboard, select Unknown, sort a table, then clear by both
   reselecting the active category and using the clear control. Check focus accessibility,
   selection state, independent sorting, and restoration of all original distributions.
4. Simulate a filter error, cancellation, and failed folder analysis. Confirm the previous
   consistent view remains, errors are visible, and a successful new folder clears the filter.
   Check pending requests cannot produce a stale or mixed view.

For the optional native walkthrough use `G:\test-pics` and compare the selected subset
against known local metadata. Check paths and photo content hashes before and after without
uploading either. Hashes alone cannot prove absence of network activity or runtime writes:
report those as unverified unless independently monitored. Existing WebView2 runtime-wide
offline behavior is also unverified. Do not overwrite an existing packaged executable just
to validate this feature.
