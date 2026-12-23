# Pic Analyzer

Pic Analyzer is a local, single-user desktop application for exploring Fujifilm photo
metadata. It reads RAF and Fujifilm-camera JPEG files without modifying the originals.

## Development prerequisites

- Windows 10 or 11, Go 1.25 or newer, Node.js 22, and the WebView2 runtime.
- Wails v2.15.0 and ExifTool 13.70. Install ExifTool from its
  [official distribution](https://exiftool.org/) and make it available on PATH.
- A small set of local Fujifilm RAF and JPEG test copies, as described in the
  [quickstart](specs/001-analyze-photo-statistics/quickstart.md).

ExifTool must be on PATH for development or packaged beside the application. The application
does not download tools at runtime.

## Run and validate

From the project directory:

```powershell
npm --prefix frontend install
go test ./...
wails dev
```

If Go reports `invalid GOSUMDB: malformed verifier id`, set
`$env:GOSUMDB = 'sum.golang.org'` in the current PowerShell session before running Go or
Wails commands. This does not change the machine-wide Go configuration.

After packaging, start the application directly with `.\build\bin\pic-analyzer.exe`.

Select a folder to analyze its accessible descendants. Folder links are not followed. Each
RAF or Fujifilm-camera JPEG counts as a separate image; JPEG files with an unknown or
non-Fujifilm manufacturer are reported and skipped. Pie charts show recorded settings and
their shares; focal length and shutter speed are grouped into ranges. Hover a slice or focus
a legend entry for details, and click a slice or activate a legend entry to pin or clear its
selection. Counts and percentages appear in the table below each chart and in the details.
Unknown appears only when that chart has unknown values.
Skipped or unreadable files are reported separately.

Range labels use whole-number focal lengths and shutter-speed denominators for readability.
Actual measurements are grouped using the original boundaries, so fractional values just
above a boundary belong to the following range.

Image files are not modified or intentionally uploaded; results are kept in memory only.
WebView2 uses a local profile and may send diagnostic or crash-report data to Microsoft;
complete offline runtime behavior has not been verified. If ExifTool is unavailable, the
application reports an error.

For the focused validation procedure, including checks that image files remain unchanged, see
the [quickstart](specs/002-interactive-pie-charts/quickstart.md).

## Package for Windows

Download and verify the official ExifTool Windows distribution and obtain its license notice.
Run the packaging script with the extracted distribution directory and the notice path:

```powershell
.\scripts\package-windows.ps1 -ExifToolDirectory 'C:\path\to\exiftool' -LicenseFile 'C:\path\to\license.txt'
```

The script builds the app and copies ExifTool, its required companion directory, and the
notice to `build\bin`. It refuses to overwrite an existing packaged ExifTool distribution.
