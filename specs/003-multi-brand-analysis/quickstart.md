# Quickstart: Multi-Brand Photo Analysis

This is a future validation guide, not evidence that the feature is already implemented.
See [spec.md](./spec.md), [data-model.md](./data-model.md), and the
[desktop interface](./contracts/desktop-interface.md).

## Prerequisites

- Windows, cached Go 1.25, existing frontend dependencies, Wails/WebView2, and the bundled
  or locally installed ExifTool. Do not install or download dependencies for this check.
- The user-authorized local collection `G:\test-pics`: currently nine Fujifilm RAF, nine
  Fujifilm JPEG, twelve Olympus ORF, and eight Lumix RW2 files. Recount at test time rather
  than assuming these numbers remain fixed. Do not modify, move, copy into the repository,
  delete, or upload photos or metadata.
- No Sony/Nikon or Olympus/Panasonic JPEG real samples were identified in that folder.
  Cover their classification, reported type, manufacturer normalization, metadata decoding,
  and distribution behavior with local synthetic records/test doubles. Mark real-file
  interoperability for unavailable formats unverified; do not download samples.

## Automated checks

From the project directory, with all dependencies cached:

```powershell
$env:GOPROXY = 'off'
$env:GOSUMDB = 'off'
$env:GOTOOLCHAIN = 'local'
$env:npm_config_offline = 'true'
$env:PIC_ANALYZER_TEST_FOLDER = ''
$env:PIC_ANALYZER_FULL_SCAN = ''
$go = Join-Path $env:USERPROFILE 'go\pkg\mod\golang.org\toolchain@v0.0.1-go1.25.0.windows-amd64\bin\go.exe'
& $go test ./...
npm --prefix frontend run build
```

Confirm failures are surfaced. Focused Go cases should include all supported extensions and
JPEG makers, common aliases, conflicting/missing manufacturer, manufacturer versus lens
maker, brand counts, denominator and Unknown, batch errors, exact shutter fractions, and
existing range boundaries. Synthetic UI data should cover independent default and reversed
sorts for every column, numeric values and exact ties, positive/zero Unknown, keyboard access,
`aria-sort`, pie/legend/selection stability, and reset versus cancellation/failure.

## Local sample check

1. In a single local PowerShell session, enumerate and hash the files under
   `G:\test-pics` before analysis. Keep the path/hash manifest local and in memory; do not
   upload or commit it. The included sample test may use its own before/after fingerprints.
2. Set `PIC_ANALYZER_TEST_FOLDER` to `G:\test-pics`, ensure the existing bundled ExifTool
   directory is available on the current session's PATH, and run the project's opt-in
   real-sample Go check. Extend that existing check during implementation to cover RAF,
   JPEG, ORF, and RW2, including a mixed-brand batch; do not count synthetic data as real.
3. Check per-format inspected counts, missing fields, error reporting, mixed-brand shares,
   and expected model/manufacturer labels against local metadata. Do not print or transmit
   filenames or photo metadata outside the local environment.
4. Re-enumerate and hash the same files after testing; compare the complete path/hash sets.
   Any missing/new path or changed content is a failure. OS-maintained access-time changes
   are allowed. Clear the opt-in environment variable after the check.
5. In a suitable local desktop session, verify all nine pies and sortable tables, hover and
   keyboard interaction, selection and sort persistence/reset, and the empty/Unknown states.
   Do not overwrite or rebuild an existing packaged executable without explicitly deciding
   where the build output should go.

Record which checks actually ran and their results. Hash comparison alone does not prove
the absence of uploads or runtime writes; without suitable monitoring, report those aspects
unverified. Do not alter shared machine-wide network or filesystem settings. The existing
WebView2 diagnostic/offline limitations remain open as documented in the previous feature's
[research](../002-interactive-pie-charts/research.md).
