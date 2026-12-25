---
description: "Implementation tasks for chart-driven photo filtering"
---

# Tasks: Filter Chart Data

**Input**: [spec.md](./spec.md), [plan.md](./plan.md), [research.md](./research.md),
[data-model.md](./data-model.md), and [desktop-interface.md](./contracts/desktop-interface.md)

**Tests**: Focused checks are required by the specification's success criteria and the
constitution. Write the relevant new tests before their implementations; retain the
existing lightweight personal-use scope.

**Format**: `[ID] [P?] [Story?] Description`. `[P]` marks independent tasks that touch
different files and have no dependency on another incomplete task in the same group.
Paths below are relative to the repository root.

## Phase 1: Setup

**Purpose**: Verify the existing project and offline validation prerequisites without
installing dependencies or changing the application.

- [X] T001 Verify the existing Go, frontend, Wails binding, and cached-dependency workflows in `go.mod`, `frontend/package.json`, `frontend/wailsjs/go/main/App.js`, and `specs/004-filter-chart-data/quickstart.md`; record missing prerequisites rather than downloading tools or fixtures.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Establish one consistent set of category identities and assignments for all
charts before implementing filtering.

- [X] T002 Add focused classification regression tests in `internal/analysis/filter_test.go` for the existing nine-chart totals and order, exact ISO/focal/shutter boundaries, equipment-label collisions, and a known label `Unknown` distinct from missing data; verify the new expectations fail before implementation.
- [X] T003 Define stable category and collection result types in `internal/analysis/model.go` according to [data-model.md](./data-model.md): `CategoryRegistryEntry.chartKind`, `CategoryRegistryEntry.id`, `CategoryRegistryEntry.label`, `CategoryRegistryEntry.unknown`, and `CategoryRegistryEntry.order`.
- [X] T004 Refactor shared classification in `internal/analysis/equipment.go`, `internal/analysis/shooting.go`, and `internal/analysis/ranges.go` so aggregation and selection use identical identities, exact ranges, equipment normalization, Unknown behavior, display labels, counts, and ordering without parsing labels.
- [X] T005 Build the per-collection registry, assignments, and full distributions from classified observations in `internal/analysis/collection.go` and `internal/analysis/model.go`, implementing [data-model.md](./data-model.md) `InspectedCollection.observations`, `InspectedCollection.registry`, `InspectedCollection.assignments`, `InspectedCollection.fullDistributions`, and `InspectedCollection.issues`; retain full-collection label disambiguation across subsets.

**Checkpoint**: Existing unfiltered results remain correct and category identities are
stable across the entire collection.

---

## Phase 3: User Story 1 - Explore a photo subset (Priority: P1) MVP

**Goal**: Select a positive slice or legend entry and see all other charts describe its
matching photos, with the source chart unfiltered.

**Independent Test**: Analyze known photos, select an ISO range and Unknown via the chart
and keyboard-accessible legend, and compare the other charts' counts, percentages, and
matching/total counts with the known subset.

### Tests for User Story 1

- [X] T006 [US1] Add focused Wails-facing filter and error tests in `app_test.go` for nine-chart subset results, positive/zero Unknown, source-chart preservation, invalid categories, and atomic failure; verify the new expectations fail before implementation.

### Implementation for User Story 1

- [X] T007 [US1] Implement subset selection and distribution calculation in `internal/analysis/filter.go` using the full registry and assignments; implement [data-model.md](./data-model.md) `ActiveFilter.collectionRevision`, `ActiveFilter.chartKind`, `ActiveFilter.categoryId`, `FilteredView.filter`, `FilteredView.matchingCount`, `FilteredView.totalCount`, and `FilteredView.distributions`, returning explicit errors for invalid inputs.
- [X] T008 [P] [US1] Retain and publish only a successfully analyzed collection, assign its revision, and expose a synchronized revision-validated Wails filter operation in `app.go`; implement [data-model.md](./data-model.md) `InspectedCollection.revision` and `ActiveFilter.collectionRevision`, and the response in `specs/004-filter-chart-data/contracts/desktop-interface.md`, without invoking a metadata reader during filtering.
- [X] T009 [P] [US1] Make selection in `frontend/src/components/DistributionChart.jsx` controlled by stable category IDs and a parent callback, including distinct known/Unknown identities, pointer and keyboard activation, disabled-pending behavior, hover previews, source highlighting, and unchanged independent table sorting.
- [X] T010 [P] [US1] Add accessible filter-status and pending-control styling in `frontend/src/App.css` consistent with the existing dashboard.
- [X] T011 [US1] Update or regenerate the affected Wails bindings in `frontend/wailsjs/go/main/App.js`, `frontend/wailsjs/go/main/App.d.ts`, and `frontend/wailsjs/go/models.ts` to match the verified Go filter and category contracts without adding dependencies.
- [X] T012 [US1] Pass controlled selection, callback, and pending state through `frontend/src/components/ShootingCharts.jsx` to each shooting chart.
- [X] T013 [US1] Connect the filter operation and all nine controlled charts in `frontend/src/App.jsx`; atomically show the returned charts, active chart/category, and matching/total counts, preserve full source distribution and issues, and surface errors while keeping the previous view and disabling conflicting actions during requests.

**Checkpoint**: User Story 1 is usable independently with a known collection and focused
checks; filter changes do not reread image files.

---

## Phase 4: User Story 2 - Change or clear the filter (Priority: P2)

**Goal**: Replace or clear the filter and preserve or reset it correctly across analysis
outcomes without rescanning photos for filter operations.

**Independent Test**: Select a category, replace it from another chart, clear it both ways,
then verify successful new analysis resets the filter while cancellation and failure retain it.

### Tests for User Story 2

- [X] T014 [P] [US2] Extend `app_test.go` with focused collection-revision, successful/failed replacement, stale-request, full-collection replacement, and metadata-reader-spy checks demonstrating filter requests perform no additional photo reads; verify the new expectations before completing the story.
- [X] T015 [P] [US2] Update `README.md` to explain single-category filtering, source versus subset charts, replacement and clear controls, matching counts, no photo rereads for filter changes, and the existing runtime-wide offline limitation.

### Implementation for User Story 2

- [X] T016 [US2] Complete replacement, same-category toggle, accessible clear control, full-result restoration, success reset, cancellation/failure preservation, and stale-response protection in `frontend/src/App.jsx`; keep per-chart sorting and the committed view unchanged until each request succeeds.

**Checkpoint**: Both stories work together; selecting a second category is evaluated against
the complete collection rather than intersecting with the prior subset.

---

## Phase 5: Polish & Cross-Cutting Validation

**Purpose**: Validate correctness, read-only behavior, and the described user experience.

- [X] T017 Run the offline Go suite and frontend build from `specs/004-filter-chart-data/quickstart.md`; record commands, outcomes, and any pre-existing warnings or missing prerequisites in that file.
- [X] T018 Exercise the synthetic pointer/keyboard walkthrough, all nine chart selections, replacement, clear without another analysis or filter request, sorted tables, pending/error behavior, and the 30-second apply/identify/clear target from `specs/004-filter-chart-data/quickstart.md`; record observed results there without claiming native behavior from browser-only checks.
- [X] T019 Where a suitable local desktop and monitoring are available, perform the native/offline and read-only walkthrough with authorized `G:\test-pics` as described in `specs/004-filter-chart-data/quickstart.md`; record actual results or explicitly mark unperformed native, network, and runtime-write checks unverified. Photo hashes alone do not prove absence of uploads.

---

## Dependencies & Execution Order

### Phase Dependencies

- Setup T001 precedes foundational work T002-T005.
- Foundational work blocks both stories. Complete T002 before T003-T005 so regression
  expectations exist before refactoring; T004 requires T003, and T005 requires T004.
- User Story 1 depends on the foundation; T006 precedes T007-T013. T007 precedes the
  backend integration T008. T008 precedes T011; T009 precedes T012; T008-T012 precede
  T013. T008, T009, and T010 are independent after T007.
- User Story 2 depends on User Story 1 because it extends the same collection and UI
  flow. T014 and T015 are independent; T014 precedes T016.
- Polish follows both stories. T017-T019 update the same quickstart record and run
  sequentially.

### User Story Dependencies

- **US1 (P1)**: Foundation only; delivers the MVP.
- **US2 (P2)**: Requires US1's working filter and collection state; independently
  verifiable by replacing and clearing a previously selected category.

### Parallel Opportunities

- After T007, T008 (`app.go`), T009 (`DistributionChart.jsx`), and T010 (`App.css`) can
  run in parallel; coordinate their shared interface using the desktop contract.
- After US1, T014 (`app_test.go`) and T015 (`README.md`) can run in parallel. T016 follows
  the regression test.
- Other tasks touch shared files or depend on earlier behavior and must remain sequential.

## Parallel Example: User Story 1

```text
T008: Implement retained collection and Wails filter operation in app.go.
T009: Implement controlled category selection in frontend/src/components/DistributionChart.jsx.
T010: Style filter status and disabled controls in frontend/src/App.css.
```

## Parallel Example: User Story 2

```text
T014: Add collection lifecycle and no-reread tests in app_test.go.
T015: Document filtering in README.md.
```

## Implementation Strategy

### MVP First

1. Complete setup and foundational classification.
2. Complete US1 and its independent known-subset check.
3. Stop and validate before adding US2.

### Incremental Delivery

1. Deliver stable classification and US1 subset exploration.
2. Add US2 replacement, clearing, and collection lifecycle behavior.
3. Run focused automated and user-facing validation; report any unavailable monitoring
   or native checks instead of treating them as passed.

## Notes

- Do not add a new dependency or test framework solely for these tasks.
- Keep all filtering local and preserve photo contents and metadata.
- A new successful analysis clears the active filter even when its collection is empty;
  cancellation or failure preserves the previous committed state.
- Do not claim real-device or offline-runtime verification without the corresponding evidence.
