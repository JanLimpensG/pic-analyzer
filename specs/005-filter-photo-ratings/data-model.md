# Data Model: Photo Ratings

## Inspected image

Extend each retained observation with exactly one rating state:

| State | Value | Meaning |
|-------|-------|---------|
| `unrated` | none | No usable embedded rating, a verified explicit zero, or only deliberately ignored Nikon camera-specific/Windows EXIF rating tags. |
| `rated` | integer 1-5 | Verified exact number of stars. |
| `invalid` | none | Present but malformed, unsupported, conflicting or detectably unreadable rating. |

The source and duplicate policy is specified in [research.md](./research.md). Fractional,
negative, out-of-range and nonnumeric values in interpreted sources never become stars or
unrated. Deliberately ignored sources are the user-requested exception. Validate state
and value together. Each RAW or JPEG remains a separate observation; skipped images do
not become observations. ExifTool warnings and errors are distinguished from absent tags.

## Selection

`RatingSelection` has `mode` of `any`, `unrated`, or `rated`; only `rated` carries a
required integer `stars` from 1 to 5. No rating (`unrated`) is the default. `any` matches
every observation including invalid; `unrated` matches only unrated; `rated` matches the
exact value. Invalid selection shapes are errors.

An optional chart selection is `(kind, categoryId)`, validated against a positive category
of the full collection, including its distinct Unknown identity. Full-collection IDs,
range assignments and disambiguated labels remain stable for the collection revision.

## Derived snapshot

The rating baseline contains all observations matching the rating selection. The combined
subset is that baseline intersected with the selected chart category, or the baseline when
no chart is selected. Each response includes the revision, both selections, total inspected
count, rating-baseline count, combined count, collection-wide invalid-rating count, and all
distributions. The selected source chart uses the rating baseline; other charts use the
combined subset. Counts include Unknown; percentages divide by the distribution's actual
denominator. For zero denominator, return empty categories with zero Unknown and render
no percentages. Preserve existing ordering and labels.

Invalid-rating count describes inspected images retained under Any and is separate from
the existing skipped-file issues. It remains visible regardless of the current selection.

## State transitions

- Successful new analysis atomically replaces the collection, clears the chart criterion,
  and selects No rating; cancellation/failure leaves the previous collection and view.
- Star N selects exactly N; clicking selected N changes to No rating. Any and No rating
  both show empty stars but have separately exposed selected states.
- Selecting/changing/clearing either filter preserves the other. A chart selection remains
  valid and clearable even when its count in the rating baseline or intersection is zero.
- Pending changes do not replace the committed state. On a failed or stale request, retain
  the last committed snapshot and surface the error.
