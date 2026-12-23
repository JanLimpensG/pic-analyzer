# Quickstart: Analyze Photo Statistics

This guide applies after implementation; the application and its dependencies are not yet
present in the repository. See the [interface contract](./contracts/desktop-interface.md)
and [data model](./data-model.md) for expected behavior.

## Prerequisites

- Windows desktop with Go, Node.js/npm, Wails v2 CLI, and Wails' Windows runtime/build
  prerequisites installed.
- ExifTool 13.70 on PATH for development, or the packaged executable and its
  `exiftool_files` companion directory alongside the application. The tool is not currently
  installed on PATH in this workspace; install it from its official distribution before
  implementation validation. The app must report a missing tool rather than download it.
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
