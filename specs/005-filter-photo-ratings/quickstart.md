# Quickstart: Validate Rating Filtering

Use [data-model.md](./data-model.md) and the [interface contract](./contracts/desktop-interface.md)
as the expected behavior. These are planned checks, not claims that implementation has passed.

## Prerequisites

Windows, the already installed Go 1.25 toolchain, Node, frontend dependencies, Wails,
WebView2, and local ExifTool. Do not download dependencies or send photos or metadata
elsewhere. Use synthetic metadata fixtures for known nonzero, conflicting and malformed
ratings; the authorized sample photos have not established nonzero rating semantics.

## Focused checks

Run from the repository root with cached dependencies:

```powershell
$env:GOPROXY = 'off'
$env:GOSUMDB = 'off'
$env:GOTOOLCHAIN = 'local'
$env:npm_config_offline = 'true'
$env:PIC_ANALYZER_TEST_FOLDER = ''
$go = Join-Path $env:USERPROFILE 'go\pkg\mod\golang.org\toolchain@v0.0.1-go1.25.0.windows-amd64\bin\go.exe'
& $go test .\internal\metadata .\internal\analysis .
npm --prefix frontend run build
```

Add focused tests for verified sources, zero/missing, 1-5, invalid/rejected and duplicate
conflicts, preserving long-format grouped identities and read-only arguments. Include
separate invalid-rating and skipped-file counts. Use known observations to verify exact,
Any and No rating; combined filters in both orders; clear each independently; rating-only
source and intersection denominators; Unknown and stable IDs; and zero intersection.
Check stale/error handling, success versus cancellation/failure reset, and a reader spy
showing no photo reads on filter changes.

## Interaction walkthrough

With a deterministic synthetic collection containing each star value, unrated and invalid
ratings, use an existing local browser harness or the native app:

1. Confirm default No rating, count and empty stars. Select 4, then 2, then 2 again; check
   four, two and zero filled stars and exact matching counts and percentages.
2. Select Any and then No rating. Confirm visible and accessible distinction, and inclusion
   of invalid images only in Any. Verify the invalid count is not called a skipped-file count.
3. Select rating and chart categories in each order; check source baseline and other-chart
   intersection, Unknown and percentages. Change rating to produce zero matches; verify
   the active chart remains independently clearable and no misleading pies are shown.
4. Exercise controls with keyboard, preserve sorting, simulate pending/error/stale responses
   and cancelled/failed analysis, then check successful new analysis resets both filters.
   Complete a select/identify/reset flow within 30 seconds.

Optionally check authorized local photos using known embedded ratings and before/after
path, content and metadata snapshots, without modifying or uploading them. The 42-image
probe documented in [research.md](./research.md) contained no verified nonzero values;
it cannot validate real nonzero mappings. Photo hashes and browser mocks do not prove
native offline behavior, absence of uploads or runtime writes. Report those as unverified
unless independently monitored. Do not overwrite an existing packaged executable.
