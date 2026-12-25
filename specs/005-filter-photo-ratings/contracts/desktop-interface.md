# Desktop Interface Contract: Rating and Chart Filters

## Analyze

On successful `AnalyzeFolder`, return and atomically publish a new collection revision,
folder, status, inspected count, skipped-file issues, invalid-rating count, and a complete
initial view with rating `unrated` and no chart selection. Compute the initial view before
publishing the new collection, so failures retain the previous collection. The initial
distributions describe unrated images, not the entire collection. Cancelled or failed
selection/analysis retains the previous collection, filters, charts and sorting.

## Filter

Provide a Wails operation accepting one revision, a `RatingSelection` and an optional
`{kind, categoryId}` chart selection as defined in [data-model.md](../data-model.md).
The operation may replace the existing `ApplyFilter` signature; keep Go, generated bindings
and React in sync. Validate the entire input, revision and full-collection chart identity.
Malformed or stale requests return a surfaced error. Valid identities remain accepted when
the rating baseline has no corresponding category. Do not invoke scan or metadata reads.

Return one consistent snapshot with revision, committed selections, total inspected,
rating-baseline and combined counts, invalid-rating count, and every distribution. The
source chart uses the baseline; other charts use the combined set. Without a chart selection
all charts use the baseline. Retain the active category identity and label separately from
the source distribution so it remains clearable when its source slice has zero count.
The collection lock/revision lifecycle must prevent publishing stale or mixed snapshots.

The frontend commits a successful snapshot as a unit, validates its revision and disables
conflicting analysis/filter actions while pending. Failed requests display an error and
retain the last committed controls and view. Clearing either criterion independently sends
the remaining criterion and does not reread images. Preserve table sorting through filter
changes; reset only on successful new analysis.

## Controls and empty states

- At the top of results, provide five keyboard-operable, individually named stars and
  separately named Any and No rating choices. Selected state is visible and available to
  assistive technology; both non-star modes have zero filled stars.
- Show active rating and chart criteria, combined count and inspected total; expose an
  independent chart-clear action even if its category is absent from the source chart.
- For an empty intersection, show an explicit no-matching-photos message and usable
  controls. Do not render misleading combined pies or percentages. If the rating baseline
  is nonempty, its active source chart may remain visible.
- Display the invalid-rating count separately from skipped-file issues: those photos are
  inspected and included in Any, not skipped. Preserve existing chart keyboard behavior.
- Explain that Nikon camera-specific and Windows/EXIF ratings are ignored; photos with
  only those sources are counted as unrated. Embedded XMP ratings remain usable.
- No photo rating editing, sidecar reads, uploads, or new online dependency.
