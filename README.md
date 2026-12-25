# Pic Analyzer

Pic Analyzer is a local, single-user desktop application for exploring photo metadata.
It reads Fujifilm RAF, Sony ARW, Nikon NEF/NRW, Panasonic/Lumix RW2, Olympus ORF, and
JPEG files from those camera brands without modifying the originals.

## Development prerequisites

- Windows 10 or 11, Go 1.25 or newer, Node.js 22, and the WebView2 runtime.
- Wails v2.15.0 and ExifTool 13.70. Install ExifTool from its
  [official distribution](https://exiftool.org/) and make it available on PATH.
- Local image samples for optional validation, as described in the
  [quickstart](specs/003-multi-brand-analysis/quickstart.md).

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
supported image file counts separately; JPEGs with missing or unsupported camera manufacturers
and RAW files with conflicting camera manufacturers are reported and skipped. Pie charts
show recorded settings and their shares, including camera brand; ISO, focal length, and shutter
speed are grouped into ranges. ISO ranges follow full-stop thresholds from 100 through 12800,
with higher values grouped together. Camera labels include the camera manufacturer, and lens labels
include the recorded lens manufacturer when available.

While finding images, the app shows an activity message. It then displays progress as candidate
files are checked in batches, including files subsequently reported as skipped or unreadable.
On Windows, ExifTool runs without opening console windows.

The photo rating control defaults to **No rating**. Select a star to match that exact rating;
select it again to return to No rating, or choose **Any** to include all inspected photos.
Stars and mode buttons also work with the keyboard. Embedded XMP ratings take precedence
over Fujifilm and Sony camera ratings. Nikon camera-specific and Windows/EXIF rating tags
are ignored for now; images with only those tags count as unrated. Other unsupported,
malformed or unreadable ratings are reported separately and included only in Any.

Hover a slice or focus a legend entry for details. Click a slice or activate a legend entry
to filter the other charts to photos in that category as well as the selected rating. The
selected chart shows the rating-matched photos before the chart filter; other charts show
the intersection. The status shows matching and total image counts. Select another category
to replace the chart filter, or select it again or use Clear chart filter to remove it without
changing the rating. Filter changes use analyzed metadata without rereading the photos.

Counts and percentages appear in the table below each chart and in the details. Click or
keyboard-activate a table heading to sort it; tables start with the largest percentage first.
Unknown appears only when that chart has unknown values. Skipped or unreadable files are
reported separately from inspected files with unusable ratings.

Range labels use whole-number ISO values, focal lengths, and shutter-speed denominators for readability.
Actual measurements are grouped using the original boundaries, so fractional values just
above a boundary belong to the following range.

Image files are not modified or intentionally uploaded; results are kept in memory only.
WebView2 uses a local profile and may send diagnostic or crash-report data to Microsoft;
complete offline runtime behavior has not been verified. If ExifTool is unavailable, the
application reports an error.

For the focused validation procedure, including checks that image files remain unchanged, see
the [quickstart](specs/003-multi-brand-analysis/quickstart.md).

## Package for Windows

Download and verify the official ExifTool Windows distribution and obtain its license notice.
Run the packaging script with the extracted distribution directory and the notice path:

```powershell
.\scripts\package-windows.ps1 -ExifToolDirectory 'C:\path\to\exiftool' -LicenseFile 'C:\path\to\license.txt'
```

The script builds the app and copies ExifTool, its required companion directory, and the
notice to `build\bin`. It refuses to overwrite an existing packaged ExifTool distribution.
