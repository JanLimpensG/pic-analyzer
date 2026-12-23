# Quickstart: Analyze Photo Statistics

See the [interface contract](./contracts/desktop-interface.md) and
[data model](./data-model.md) for expected behavior.

## Prerequisites

- Windows desktop with Go 1.25 or newer, Node.js/npm, Wails v2 CLI, and Wails' Windows runtime/build
  prerequisites installed.
- ExifTool 13.70 on PATH for development, or the packaged executable and its
  `exiftool_files` companion directory alongside the application. Install or package it from
  its official distribution before validation. The app reports a missing tool rather than
  downloading it.
- A disposable local fixture folder with at least two Fujifilm RAF files and two
  Fujifilm-camera JPEG files with known metadata. Include repeated and differing chart values.
- A few separate examples: a JPEG with missing manufacturer, a non-Fujifilm JPEG, an
  unreadable image, and a recognized unsupported image format. Use test copies, not originals.
- A note of the expected distributions, including any unknown values, for the four eligible
  images; RAF and JPEG versions count independently.

## Build and Focused Checks

From the repository root, after dependencies and application files are installed:

```powershell
go test ./...
npm --prefix frontend run build
```

Both commands must complete successfully. The Go tests use the standard `testing` package
and focus on metadata normalization, aggregation, read-only behavior, and error reporting.

For an optional read-only check of real local images, set the following for the current
PowerShell session and run the test. The full scan is optional; omit
`PIC_ANALYZER_FULL_SCAN` to check only four samples.

```powershell
$env:PATH = "$PWD\build\bin;$env:PATH"
$env:PIC_ANALYZER_TEST_FOLDER = 'C:\path\to\photos'
$env:PIC_ANALYZER_FULL_SCAN = '1'
go test ./internal/analysis -run '^TestRealFujifilmSamples$' -v -count=1
```

## Desktop Walkthrough

1. Before analysis, record file hashes and modification times for the test images, for example
   with `Get-FileHash` and `Get-Item`. Keep the record outside the selected folder.
2. From the repository root, run `wails dev`, choose the fixture folder, and wait for completion.
3. Verify that the application displays the folder, inspected count, and charts for aperture,
   focal length, lens, camera, ISO, shutter speed, capture month, and format. Compare counts
   and percentages to the known values, including unknown counts.
4. Confirm that unsupported and unreadable files, non-Fujifilm JPEGs, and JPEGs with unknown
   manufacturer are reported and excluded. An empty folder produces a no-data state. Canceling
   a new selection preserves the current results.
5. Recheck the fixture files' hashes and modification times. They must be unchanged, and the
   application must not create or modify any other user data.
6. Confirm the main equipment and exposure distributions can be identified within two
   minutes after results appear, and that incomplete results explain the issue.

No large fixtures or multi-participant usability study are required for this personal-use
release.

## Validation status

The Go checks, Windows build, browser-based dashboard check, and read-only checks against
local Fujifilm samples and a full collection passed. A native desktop interaction walkthrough
remains unverified because desktop interaction permission was not enabled. The packaged
application can be opened manually to complete that walkthrough.
