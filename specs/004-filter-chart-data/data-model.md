# Data Model: Filter Chart Data

## InspectedCollection

- **revision**: Opaque nonempty identifier unique to each successful analysis in this app
  session; used to reject requests for replaced collections.
- **observations**: Ordered eligible, readable image observations from the last successful
  scan. One entry represents one file, including RAW/JPEG counterparts separately.
- **registry**: One full-collection category registry per chart.
- **assignments**: Exactly one category identity for every observation and chart, including
  Unknown for missing or unusable values.
- **fullDistributions**: Complete-collection counts, percentages, and ordered categories.
- **issues**: Existing skipped/inaccessible file reports, not part of filter denominators.

The collection is constructed before publication. Successful analysis replaces it and
clears the UI filter, including for an empty collection. Cancellation or failure leaves the
previous collection and committed filter intact.

## CategoryRegistryEntry

- **chartKind**: One of `aperture`, `focalLength`, `lens`, `camera`, `cameraBrand`, `iso`,
  `shutterSpeed`, `captureMonth`, or `format`.
- **id**: Opaque, nonempty identity unique within the chart and collection revision; it is
  distinct from display text and stable across all subset distributions for that revision.
- **label**: Existing human-readable full-collection label; collisions between equipment
  identities are disambiguated using the full collection rather than the current subset.
- **unknown**: Whether this is the missing/unusable category. Exactly one conceptual Unknown
  category exists per chart even if its count is zero. Its ID cannot collide with a known
  category, including one whose recorded label is `Unknown`.
- **order**: Existing chart display order; ranges retain their current numeric order.

Classification must be shared with aggregation: preserve existing full-collection equipment
normalization, range boundaries, positive-value validation, brand handling, and all other
current grouping semantics. Identity must distinguish equipment manufacturer/model pairs
even if their displayed labels could collide.

## ActiveFilter

- **collectionRevision**: Must match the currently published collection.
- **chartKind**: Must identify an existing chart.
- **categoryId**: Must identify a positive-count category in that full-collection chart.
  Categories offered by a filtered chart are drawn from this same registry.

There is zero or one committed filter. Selecting a different visible category replaces it,
evaluating membership against the entire collection. Selecting the same category or clearing
the filter returns to no filter. Selecting an invalid, missing, or stale identity is an
error and cannot change the committed view.

## FilteredView

- **filter**: The validated active filter.
- **matchingCount**: Number of observations whose assignment for `chartKind` equals
  `categoryId`; positive for a valid selection.
- **totalCount**: Total observations in the current collection.
- **distributions**: All nine charts in existing order. The source chart is its complete
  distribution; all others aggregate exactly the matching observations.

For each subset chart, its denominator equals `matchingCount`; known category counts plus
Unknown equal the denominator, and each percentage is count divided by that denominator
times 100. Only positive known categories and positive Unknown appear in chart interactions.
Full and filtered category IDs and labels refer to the same full-collection registry.

The UI commits the filter, counts, and all distributions atomically after success. A failed
request preserves the previous committed view. Per-chart sort and transient hover remain
presentation state, not part of the filter or collection.
