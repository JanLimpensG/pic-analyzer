# Data Model: Analyze Photo Statistics

## Collection Analysis

- **selectedFolder**: Absolute local path chosen by the user; retained in memory only.
- **status**: In progress, completed, or failed. A completed analysis may be incomplete.
- **inspectedCount**: Number of eligible, readable image files included in statistics.
- **issues**: Skipped or unreadable files and inaccessible folders with their paths and reasons.
- **distributions**: One distribution for each requested statistic.

A new analysis starts after a folder is selected. On success it replaces the previous results,
including when it finds no eligible images; a selection cancellation or failed selected-folder
read leaves previous results intact. Incomplete results have at least one issue.

## Image Observation

An in-memory observation represents one successfully inspected image file.

- **path**, **format**: Local path and either Fujifilm RAF or JPEG.
- **manufacturer**, **camera**, **lens**: Recorded text when present.
- **aperture**, **focalLength**, **iso**, **shutterSpeed**: Recorded values when valid.
- **captureMonth**: Recorded capture year and month, without a time-zone conversion.

RAF is treated as Fujifilm RAW. JPEG is eligible only when its manufacturer identifies
Fujifilm after trimming whitespace and ignoring case. A JPEG with missing or unusable
manufacturer is reported as unverified; a JPEG with another manufacturer is out of scope.
Unreadable images do not become observations. Missing or invalid chart values are unknown,
not inferred. RAW and JPEG versions of a capture are separate observations.

## Distribution

- **kind**: Aperture, focal length, lens, camera, ISO, shutter speed, capture month, or format.
- **categories**: Normalized value, display label, count, and percentage for each known value.
- **unknownCount**: Number of observations without a usable value, for metadata distributions.
- **denominator**: The collection's inspected count, shared by every distribution.

Equivalent recorded values map to the same category. Every observation contributes exactly
once per distribution, either to a known category or to unknown. Format is known for every
observation. Percentage is `100 * count / inspectedCount`; when the denominator is zero,
show a no-data state instead of calculating a percentage. Show unknown count even when zero.
Display aperture as f-number, focal length in millimeters, shutter speed in seconds, and
capture month as year and month.

## Analysis Issue

- **path**: Affected local file or folder.
- **kind**: `unsupported`, `unverified_jpeg`, `non_fujifilm_jpeg`, `unreadable_image`, or
  `inaccessible_folder`.
- **message**: Human-readable explanation.

Counts are derived from issue kinds. An inaccessible selected folder is a failed analysis,
not an empty collection; inaccessible descendants are issues and do not prevent analysis of
accessible files. Recognized unsupported images are reported, ordinary non-image files are
ignored, and folder links are not followed.
