# Implementation Plan: Filter Chart Data

**Branch**: `004-isolating-stats` | **Date**: 2026-12-25 | **Spec**: [spec.md](./spec.md)

The setup script reported `004-filter-chart-data` as its feature-derived branch value; the
actual checked-out Git branch is `004-isolating-stats`.

## Summary

Keep the most recent successfully analyzed image observations in the Go application, together
with stable category assignments. Selecting one category requests fresh distributions for
its full-collection subset without rereading photos. The source chart remains unfiltered;
all others use the subset. React owns the active selection and commits an entire successful
response at once, preserving existing chart interaction and independent table sorting.

## Technical Context

**Language/Version**: Go 1.25; JavaScript/JSX with Node.js 22.

**Primary Dependencies**: Wails 2.15, React 19, Recharts 3.11, existing local ExifTool.

**Storage**: Process memory for the current collection, category assignments, and chart
results; no new persistent data store.

**Testing**: Focused Go unit/integration tests, existing Go suite and frontend production
build, synthetic UI checks, and a local native walkthrough where available.

**Target Platform**: Windows desktop with WebView2.

**Project Type**: Single-user desktop application.

**Performance Goals**: Apply, identify, and clear a filter within the specification's
30-second walkthrough; measure rather than assume memory or responsiveness for large
collections. No unrequested hard collection-size cap.

**Constraints**: Preserve exact range boundaries, source-chart/full-collection semantics,
Unknown behavior, keyboard access, read-only photo operations, local-only filtering,
error reporting, and existing table sorts. Runtime-wide offline behavior is not verified.

**Scale/Scope**: One active filter across nine existing charts; one current collection.
Each file counts independently. No multi-filter intersection or persistent filter history.

## Constitution Check

| Principle | Before design | After design |
|-----------|---------------|--------------|
| Single-user simplicity | PASS: one local collection and one active filter. | PASS: existing desktop process and bindings only. |
| Read-only operation | PASS: filter already analyzed metadata only. | PASS: filtering performs no photo reads or writes; no new network calls. |
| Image metadata statistics | PASS: reuse current categories and Unknown handling. | PASS: shared classification, stable identities, and subset denominators. |
| Complete documentation | PASS: document changed interfaces and behavior. | PASS: update relevant code documentation and README. |
| Verifiable correctness | PASS: focused statistics, interactions, and failure checks planned. | PASS: boundary, identity-collision, lifecycle, no-reread, and UI checks specified. |

No constitutional exception is required. Existing WebView2 diagnostic behavior remains
outside the scope of this feature and must not be reported as verified offline compliance.

## Project Structure

### Documentation (this feature)

```text
specs/004-filter-chart-data/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── contracts/desktop-interface.md
├── quickstart.md
└── tasks.md              # Created later by /speckit-tasks
```

### Source Code (repository root)

```text
app.go                                # Wails lifecycle, collection, filter binding
internal/analysis/
├── equipment.go, shooting.go        # Existing category construction
├── ranges.go, model.go              # Shared grouping and distribution contracts
├── scan.go                          # Existing read-only collection acquisition
└── *_test.go                        # Focused statistics and lifecycle checks
internal/metadata/observation.go      # Per-image recorded fields
frontend/src/
├── App.jsx, App.css                  # Filter state, status, clear control, styling
└── components/
    ├── DistributionChart.jsx         # Controlled selection; hover and sorting
    └── ShootingCharts.jsx             # Pass filter state and callbacks
frontend/wailsjs/                     # Regenerated bindings if binding signatures change
README.md                             # User-facing filtering and offline limitations
```

**Structure Decision**: Extend existing Go analysis and React dashboard. Keep observations
inside Go; only category identities and aggregated data cross the desktop interface. Reuse
the current range and equipment logic rather than duplicate it in the frontend.

## Design and Implementation Sequence

1. Refactor classification so each inspected observation has one stable category identity
   per chart, including a distinct Unknown identity, and a full-collection registry owns
   display labels. Preserve current grouping, counts, order, and disambiguation; do not
   infer identities from displayed text. See [research.md](./research.md).
2. Build subset distributions from the same category assignments and registry. Return the
   original distribution for the active source chart and subset distributions for all
   others, including correct Unknown counts and denominators.
3. Retain the successful collection in `App`; replace it only after a complete successful
   scan. Expose a validated filter operation scoped to a collection revision. Serialize
   collection replacement and filtering safely; invalid or stale requests return errors.
   No filter operation invokes the scanner or metadata reader.
4. Lift persistent selection to `App.jsx`, pass controlled selection and callbacks to all
   charts, and preserve local hover and per-table sort state. Show the filter and counts
   with an accessible clear control. Keep the prior complete view until a filter response
   succeeds; report failures. Disable conflicting filter/folder actions while a request is
   pending so late responses cannot overwrite newer state. Preserve the existing
   success-reset and cancellation/failure behavior for folder selection.
5. Add focused tests and update directly relevant documentation. Verify the feature against
   [quickstart.md](./quickstart.md), recording native or monitoring limitations honestly.

See the [desktop interface contract](./contracts/desktop-interface.md) and
[data model](./data-model.md) for invariants, lifecycle, and response structure.
