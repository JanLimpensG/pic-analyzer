# Data Model: Multi-Brand Photo Analysis

The application continues to analyze files in memory; no database, saved results, or remote
service is introduced.

## Inspected Image

One readable, eligible image file contributes once to every distribution.

| Field | Constraints and meaning |
|-------|-------------------------|
| `path` | Local source path; used for analysis and issue reporting, never written to. |
| `format` | Recorded/validated supported format: RAF, ARW, NEF, NRW, RW2, ORF, or JPEG. Keep file-format chart semantics consistent with the existing application. |
| `cameraManufacturer` | Recorded value, normalized to Fujifilm, Sony, Nikon, Panasonic, or Olympus when recognized; absent means unknown. Do not infer it from the file extension. |
| `cameraModel` | Recorded camera model; absent or blank means unknown. |
| `lensManufacturer` | Recorded lens manufacturer independent of the camera; absent or blank means unknown and must not be inferred from camera make. |
| `lensModel` | Recorded lens model; absent or blank means unknown. |
| `shootingValues` | Existing aperture, focal length, ISO, shutter duration, and capture month, with missing/invalid values preserved as unknown. |

Supported RAW files with a missing camera manufacturer remain eligible. A recorded camera
manufacturer that conflicts with the expected RAW type causes exclusion with a visible issue.
JPEGs with missing or unsupported manufacturer are excluded with an issue. Classification
must validate actual file type as well as extension; legitimate ExifTool type aliases must
be verified instead of assumed.

## Equipment Category

Equipment grouping uses the corresponding known manufacturer and model, not the camera
manufacturer for lenses. Models with different known manufacturers remain separate even if
their names match; an unavailable manufacturer does not discard the known model. Display a
manufacturer only once when it is already present in the model label. A missing model is
Unknown rather than an invented manufacturer-only category. Keep grouping identity separate
from display formatting if otherwise distinct categories would have identical labels.

## Distribution

Reuse the existing result structure: `kind`, `categories` of `{label, count, percentage}`,
`unknownCount`, and `denominator`. Add `cameraBrand` to the existing eight kinds. For each
distribution:

- `denominator` equals the inspected-image count.
- Category counts plus `unknownCount` equal `denominator`.
- Percentages use unrounded `100 * count / denominator` before display rounding.
- Only positive-count known categories and positive-count Unknown are displayed in a pie,
  legend, and table. Empty collections retain the existing empty state.
- The brand distribution uses normalized recorded camera manufacturers; missing manufacturer
  counts as Unknown. RAW and JPEG counterparts are separate files.

## Table Ordering

Each chart owns independent transient `column` and `direction` state. The default is Share
descending; activating a different column selects Value ascending or Images/Share descending;
activating the selected column reverses its direction. Numeric sorts use counts or unrounded
percentages, not formatted text. Ties use label ascending. Unknown participates as a regular
positive-count row and no zero Unknown row is created. Sort a derived row list without
changing pie/legend order, category identifiers, pinned selection, or another table's state.

On successful analysis, even for the same folder, the existing collection-version key resets
table order and selections. Cancellation and errors preserve the displayed collection and
its state.

## Issue

Keep skipped or unreadable files separate from the inspected total. Preserve missing-JPEG
manufacturer reporting and update unsupported-brand wording; add an explicit, visible reason
for RAW manufacturer/type conflicts. Tool-wide or selected-root failures remain errors rather
than successful empty results.
