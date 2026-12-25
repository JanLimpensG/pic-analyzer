# Desktop Interface Contract: Filter Chart Data

## Initial analysis

`SelectFolder` retains its existing cancellation and error behavior. A successful
`AnalyzeFolder` returns the existing result plus a collection revision and stable category
IDs for chart categories, including a usable identity for a positive Unknown category.
The backend publishes the corresponding retained collection only when analysis has succeeded.
An unsuccessful call does not replace it.

The result continues to contain folder, inspected count, issues, and all nine complete
distributions. Each known category contains its ID, label, count, and percentage. Unknown
retains its count and receives a distinct usable ID without conflating it with a known
category labeled `Unknown`. The exact JSON field names for the addition should be consistent
between Go, regenerated Wails bindings, and React.

## Filter request and response

Expose a Wails-bound filter operation with input equivalent to:

```text
collectionRevision: string
chartKind: string
categoryId: string
```

Validate all three against the currently published collection and its positive-count full
chart category. Invalid, stale, unavailable, or failed requests return a surfaced error,
not an empty success. Filtering never invokes `Scan`, `Read`, or `ReadBatch`.

On success return the same revision, the selected chart and category identity, matching and
total counts, and all nine distributions. Source distribution uses the full denominator;
every other distribution uses the matching denominator. Counts, labels, IDs, Unknown, and
ordering obey [data-model.md](../data-model.md). Responses are derived as one consistent
snapshot; collection replacement and filtering must not race.

The frontend retains the full result and restores it on clear without requesting or reading
images. While an analysis or filter request is pending, disable competing folder and filter
actions. Once a filter succeeds, atomically publish the new filter and all its distributions.
If it fails, surface the error and keep the prior committed filter and charts. On successful
new analysis clear the filter; on cancelled or failed analysis retain it.

## UI and accessibility

- Clicking a pie slice or clicking/keyboard-activating its legend item selects its stable
  identity. Selecting the active item again clears it. Hover/focus alone only previews.
- The source pie and legend show the full distribution with the active category emphasized;
  the rest show the selected subset. When another chart is chosen its visible category is
  evaluated against the complete collection, not intersected with the previous selection.
- Show the chart name, category label, matching count, total count, and a keyboard-operable
  clear button. Expose active legend state and filter status to assistive technology.
- Preserve each chart's table sort across filter updates and preserve the existing reset on
  successful new analysis. Keep issue reporting independent of filters.
- If all values for a filtered chart are unknown, show its Unknown slice and existing
  no-known-values message; omit zero-count Unknown.
