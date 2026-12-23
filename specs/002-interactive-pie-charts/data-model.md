# Data Model: Interactive Pie Charts

The existing Wails result remains an in-memory value; no database or saved analysis is added.

## Observation

One inspected Fujifilm RAF or Fujifilm-camera JPEG contributes once to each distribution.
Its focal length is a recorded numeric value in millimeters; its shutter speed is a recorded
duration in seconds. Missing, non-finite, zero, or negative measurements are unknown.
Other missing or unusable metadata remains unknown rather than being inferred.

## Distribution

The existing `Distribution` response contains:

| Field | Meaning |
|---|---|
| `kind` | One of `aperture`, `focalLength`, `lens`, `camera`, `iso`, `shutterSpeed`, `captureMonth`, or `format`. |
| `categories` | Known nonempty categories, each with `label`, `count`, and `percentage`. |
| `unknownCount` | Number of inspected images lacking a usable value for this chart. |
| `denominator` | Number of inspected images in the collection. |

For each distribution, the sum of category counts plus `unknownCount` equals `denominator`.
Each category percentage is `100 * count / denominator` when the denominator is positive.
Unknown uses the same denominator. Empty collections are rendered as the existing empty
state, avoiding division by zero.

## Range Category

Focal-length values are assigned in order to `(0,15]`, `(15,20]`, `(20,24]`, `(24,35]`,
`(35,50]`, `(50,70]`, `(70,100]`, `(100,200]`, `(200,400]`, or `(400,infinity)` mm.

Shutter durations in seconds are assigned in order to `(0,1/1000]`, `(1/1000,1/500]`,
`(1/500,1/250]`, `(1/250,1/125]`, `(1/125,1/60]`, `(1/60,1/30]`, `(1/30,1]`,
or `(1,infinity)`.

Labels use whole-number focal lengths and shutter-speed denominators for readability; they
do not express every fractional endpoint. Every positive valid value belongs to exactly one
interval. Compare numeric values before display formatting; verify
the representation of recorded fractional exposure times at the boundaries rather than
rounding nearby values into another range.

## Chart Selection

Each rendered chart keeps an optional pinned category and transient pointer/focus emphasis
in memory. Hovering a slice or focusing a legend entry reveals it only while no selection
is pinned. Clicking or keyboard-activating an entry toggles its selection; selecting a
different entry replaces the selection. Selection never filters observations or changes
counts. A successful analysis replaces the collection and resets every chart selection,
even for the same folder; cancellation or failure retains the displayed result.

## Issues

Existing skipped and inaccessible item issues remain separate from distributions. A folder
or image unavailable without network access must be reported rather than fetched or counted
as an inspected image.
