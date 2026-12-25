# Research: Filter Chart Data

## Retaining analyzed data

- **Decision**: Keep one immutable successful collection of `metadata.Observation` values
  and its category assignments in the Go application. Replace it only after another
  analysis succeeds; release the old collection thereafter.
- **Rationale**: `app.go` currently discards observations after aggregating them. Filtering
  needs relationships between fields on the same image, which aggregated totals cannot
  reconstruct. In-memory reuse avoids repeating metadata reads and avoids sending per-image
  data to the UI.
- **Alternatives considered**: Rescan on every click (violates no-reread requirement);
  send all metadata to React (duplicates data and grouping logic); persistent cache
  (unnecessary for a personal single-session feature).

## Category identities and distribution logic

- **Decision**: Classify each observation once per chart using shared Go classification
  functions, and maintain per-collection stable opaque category IDs, including an explicit
  Unknown ID. Build a full-collection registry of category IDs, labels, and ordering;
  filtered distributions reuse that registry and omit zero-count categories.
- **Rationale**: `distributeRanges` has inclusive numeric bounds and validation that must
  be identical for filtering and charting. `distributeEquipment` identifies a model by
  normalized manufacturer/model, while labels are disambiguated based on which identities
  appear. Recalculating labels independently for subsets can change them or merge distinct
  models. Stable identities and full-collection labels avoid those failures, including a
  recorded value literally named `Unknown`.
- **Alternatives considered**: Match displayed labels or parse rounded range labels
  (ambiguous and incorrect for fractional boundaries); implement grouping separately in
  JavaScript (risks drift); aggregate each image independently (equipment disambiguation
  depends on the entire collection).

## Interaction and consistency

- **Decision**: The frontend owns a single committed filter and requests a complete response
  for a category ID. The backend applies it to the full collection, regardless of which
  subset was previously displayed. Keep the selected chart's full distribution; show
  matching-subset distributions elsewhere. Clear uses the already available unfiltered
  result. Disable conflicting actions during requests and scope requests to a collection
  revision; publish the response and selection together only on success.
- **Rationale**: This preserves the specified replacement, reversible navigation, source
  chart, and failure semantics while preventing stale or mixed chart states. Existing
  `DistributionChart.jsx` keeps pin state locally; moving only the persistent selection
  upward preserves independent hover and sorting.
- **Alternatives considered**: Combine selections (not specified); filter the source chart
  too (hides alternatives); optimistic updates without rollback (can misrepresent failures);
  allow unsynchronized overlapping requests (can display stale results).

## Validation and operational constraints

- **Decision**: Add focused Go tests for all chart classifiers, boundaries, Unknown,
  equipment collisions, collection replacement, invalid/stale requests, and a reader spy
  proving filtering causes no additional reads. Exercise real UI interactions with synthetic
  local data, plus a native walkthrough if available.
- **Rationale**: These cover the new behavior without an oversized test suite or new
  dependencies. A file hash proves content stability, not absence of network requests.
- **Alternatives considered**: Assume a production build establishes interaction correctness
  or use sample hashes to claim network isolation (neither is sufficient).

All design choices are resolved; no external research or new dependencies are required.
