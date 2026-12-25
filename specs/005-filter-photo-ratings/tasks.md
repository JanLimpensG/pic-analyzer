---
description: "Implementation tasks for photo-rating filtering"
---

# Tasks: Filter Photo Ratings

**Input**: [spec.md](./spec.md), [plan.md](./plan.md), [research.md](./research.md),
[data-model.md](./data-model.md), [desktop interface contract](./contracts/desktop-interface.md)
and [quickstart.md](./quickstart.md).

**Organization**: Shared extraction and view calculation are foundational. User-story
phases add complete, independently checkable interactions in priority order. Tests are
focused on the specification's scenarios and the constitution's correctness requirements.

## Phase 1: Setup

**Purpose**: Establish evidence for interpreting embedded ratings without downloads.

- [ ] T001 Verify the rating group and numeric semantics for each planned embedded source using bundled local documentation or known fixtures; record verified mappings and remaining limitations in `specs/005-filter-photo-ratings/research.md`, and classify unverified values conservatively as specified there.

---

## Phase 2: Foundational

**Purpose**: Build the shared read-only rating model and revision-independent view
calculation required by every story.

### Focused tests

- [ ] T002 [P] Add focused failing grouped ExifTool decoding and read-only-argument tests in `internal/metadata/exiftool_test.go` for missing, zero, 1-5, invalid/rejected values, duplicate keys, source precedence, conflicts and detectable read errors, consistent with verified sources in `specs/005-filter-photo-ratings/research.md`.
- [ ] T003 [P] Add focused failing collection-view tests in `internal/analysis/filter_test.go` for rating modes, invalid selection shapes, stable full-collection identities, intersection counts, source versus combined denominators, Unknown and zero subsets.

### Implementation

- [ ] T004 Implement the observation rating representation in `internal/metadata/observation.go`, enforcing [data-model.md](./data-model.md) `Inspected image.State` and `Inspected image.Value` together.
- [ ] T005 Extend read-only batch extraction and decoding in `internal/metadata/exiftool.go` to preserve grouped duplicate rating identities, apply verified source precedence and invalid/unreadable handling, retain existing metadata precedence, and surface process or record failures.
- [ ] T006 Define validated request and snapshot types in `internal/analysis/model.go`, implementing [data-model.md](./data-model.md) `RatingSelection.mode`, `RatingSelection.stars`, `chart selection.kind` and `chart selection.categoryId`, and keeping invalid-rating counts separate from skipped-file issues.
- [ ] T007 Extend retained collection and filtering in `internal/analysis/collection.go` and `internal/analysis/filter.go` to calculate rating baselines and optional chart intersections from retained observations, implementing [data-model.md](./data-model.md) `Derived snapshot.rating-baseline count`, `Derived snapshot.combined count` and `Derived snapshot.distributions`; keep full-collection identities and labels stable, allow a valid identity with zero current matches, and return safe empty distributions.

**Checkpoint**: Metadata extraction and view calculation support all specified modes
without photo rereads; the existing desktop remains intact until integration.

---

## Phase 3: User Story 1 - Filter by a star rating (Priority: P1)

**Goal**: Select an exact star rating using an accessible control and see consistent
statistics; default to No rating on successful analysis.

**Independent Test**: With known 1-5-star and unrated images, select each rating and
compare counts and charts; select 4, 2, 2 using pointer and keyboard and confirm four,
two, then zero filled stars and corresponding exact or unrated results.

### Focused tests

- [ ] T008 [P] [US1] Add focused failing binding tests in `app_test.go` for initial No rating, revision validation, exact-rating requests, consistent snapshots, surfaced errors and no metadata reads during filtering.

### Implementation

- [ ] T009 [US1] Update `app.go` to compute the default No rating view before publishing a successful collection and expose a revision-checked atomic filter operation; preserve the previous collection on cancellation or failure and keep existing chart filtering operational.
- [ ] T010 [US1] Regenerate affected Wails bindings in `frontend/wailsjs/go/main/App.js` and `frontend/wailsjs/go/main/App.d.ts` and update generated model bindings if required by the contract.
- [ ] T011 [P] [US1] Implement five named, keyboard-operable stars with exact-selection and selected-star-to-No-rating behavior in `frontend/src/components/RatingFilter.jsx`; expose selected state without relying on color.
- [ ] T012 [P] [US1] Add accessible rating-control and selection styling in `frontend/src/App.css`.
- [ ] T013 [US1] Integrate the rating control and atomic revision-bound snapshots in `frontend/src/App.jsx`, retaining current chart interaction, showing active rating and matching/total counts, disabling competing requests, and preserving the last consistent view on errors.

**Checkpoint**: US1 is usable independently; existing chart filtering is not silently
discarded while the rating-aware interface is integrated.

---

## Phase 4: User Story 2 - Explore any or unrated photos (Priority: P2)

**Goal**: Make Any and No rating explicitly distinguishable and handle invalid and empty
rating results without treating retained images as skipped.

**Independent Test**: With rated, unrated and invalid metadata, compare Any and No rating
counts, verify invalid images appear only in Any, and select a mode with zero matches to
confirm the explicit empty state and usable controls.

### Focused tests

- [ ] T014 [US2] Extend focused tests in `internal/analysis/filter_test.go` and `app_test.go` for Any versus No rating, invalid-rating counts distinct from skipped issues, and empty rating-only snapshots.

### Implementation

- [ ] T015 [P] [US2] Add distinct, visibly and accessibly selected Any and No rating choices to `frontend/src/components/RatingFilter.jsx`, with both modes displaying zero filled stars.
- [ ] T016 [US2] Display invalid-rating counts separately from skipped-file issues and show a usable no-matching-photos state in `frontend/src/App.jsx` and `frontend/src/App.css`, preserving the existing `frontend/src/components/AnalysisIssues.jsx` semantics.

**Checkpoint**: Any, No rating and exact-star modes remain distinguishable and work for
empty and invalid-rating collections.

---

## Phase 5: User Story 3 - Use ratings with chart exploration (Priority: P3)

**Goal**: Preserve both criteria independently while charts show the correct baseline
and intersection, including when a selected chart category has no matches.

**Independent Test**: Select a chart category and rating in both orders, compare matching
counts and percentages with the intersection, then clear each criterion independently.
Change the rating to yield zero matches and confirm the chart filter remains clearable.

### Focused tests

- [ ] T017 [P] [US3] Extend `internal/analysis/filter_mixed_test.go` with focused rating/chart intersection, empty selected category, source-baseline denominator, Unknown and stable-label cases.
- [ ] T018 [P] [US3] Extend `app_test.go` with focused successful, cancelled, failed and stale collection/filter cases, verifying both criteria and the previous view survive unsuccessful updates.

### Implementation

- [ ] T019 [US3] Complete independent chart-selection and rating transitions in `frontend/src/App.jsx`, retaining the selected chart identity and label when absent from the source distribution and clearing either criterion without clearing the other.
- [ ] T020 [P] [US3] Adapt `frontend/src/components/DistributionChart.jsx` and `frontend/src/components/ShootingCharts.jsx` to use the rating-only source and combined distributions, preserve chart keyboard interaction and table sorting, and avoid misleading empty-subset pies.
- [ ] T021 [US3] Verify and complete lifecycle integration in `app.go` and `frontend/src/App.jsx`: successful new analysis resets both criteria and table sorting; cancellation, failure, stale results and pending actions preserve the committed view.

**Checkpoint**: Both filters compose in either order; zero matches remain understandable
and independently recoverable.

---

## Phase 6: Polish and Cross-Cutting Validation

- [ ] T022 [P] Document rating-source limitations, exact/Any/No rating controls and combined chart behavior in `README.md`; document changed code interfaces and important failure modes in the affected Go and React files.
- [ ] T023 Run the focused offline Go tests and frontend build from `specs/005-filter-photo-ratings/quickstart.md`, fixing regressions in the touched implementation files without adding dependencies.
- [ ] T024 Run the synthetic pointer/keyboard walkthrough, including the 30-second flow, and locally compare photo paths, contents and embedded metadata before and after analysis as required by `specs/005-filter-photo-ratings/spec.md`; record actual results and explicitly unverified native, network and nonzero-source behavior in `specs/005-filter-photo-ratings/quickstart.md`.

---

## Dependencies & Execution Order

### Phase dependencies

1. Setup T001 precedes metadata tests and extraction so fixtures reflect verified semantics.
2. Foundational T002-T007 precede all user-story implementations. Write T002 and T003
   before T004-T007; T004 precedes T005, T006 precedes T007, and T005 precedes T007.
3. US1 depends on the foundation; T008 precedes T009, T009 precedes T010 and T013,
   and T011/T012 precede T013.
4. US2 depends on the US1 control and snapshot integration; T014 precedes T015-T016,
   and T015 precedes T016.
5. US3 depends on US1 and US2's integrated controls and empty state; T017/T018 precede
   T019-T021, and T019/T020 precede T021. The foundational calculation already supports
   both criteria so chart functionality is not regressed in earlier increments.
6. Polish follows all stories; T023 and T024 run after the implementation and relevant
   documentation updates. Complete each checkpoint before moving on.

### Parallel opportunities

- After T001, T002 and T003 touch separate test files and can be written together.
- In US1, T011 and T012 can proceed together after the foundation; T008 is independent
  of these files and precedes backend binding implementation.
- In US2, T015 is independent of unrelated work but T016 must integrate its control.
- In US3, T017 and T018 touch separate test files; after they pass their test-first
  checkpoint, T019 and T020 touch separate frontend files and can proceed together.
- T022's `README.md` update may run separately from validation, but documentation changes
  to code files must not overlap implementation edits.

## Parallel Examples

### User Story 1

After the foundation, implement T011 in `frontend/src/components/RatingFilter.jsx` and
T012 in `frontend/src/App.css` concurrently; integrate both in T013 only after completion.

### User Story 2

After US1, add the Any/No rating control in T015 while another worker prepares independent
validation evidence for T014; integrate UI state in T016 after both complete.

### User Story 3

Write T017 in `internal/analysis/filter_mixed_test.go` and T018 in `app_test.go` in
parallel, then implement T019 in `frontend/src/App.jsx` and T020 in the chart components
in parallel before the lifecycle integration in T021.

## Implementation Strategy

- **MVP**: Complete setup, foundation and US1, then verify exact-star selection and the
  default No rating state without breaking existing chart interaction.
- **Incremental delivery**: Add US2's Any/No rating and empty states, then US3's full
  independent chart-filter interaction. Validate each story against its independent test.
- **Final validation**: Run the offline focused checks and document actual results.
  Do not claim real nonzero camera ratings or native offline/network behavior were verified
  without suitable evidence. Do not modify or upload user photos.
