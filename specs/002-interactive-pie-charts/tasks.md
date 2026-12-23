# Tasks: Interactive Pie Charts

**Input**: [spec.md](./spec.md), [plan.md](./plan.md), [research.md](./research.md),
[data-model.md](./data-model.md), [desktop-interface.md](./contracts/desktop-interface.md),
and [quickstart.md](./quickstart.md).

**Execution update**: The user directed implementation of the charts to proceed without
waiting for the offline gate and clarified that the concern was pictures being uploaded.
Do not upload photos or other user data. Offline compliance of Wails/WebView2 remains
unverified; T002-T006 remain incomplete and must not be reported as passed. Do not change
shared machine-wide settings or download tools.

**Format**: `[P]` marks tasks that can run concurrently once their stated prerequisites are
complete. `[US1]`, `[US2]`, and `[US3]` identify the specification's user stories.

## Phase 1: Setup

- [X] T001 Verify the existing Wails, Go, React, Recharts, WebView2, and local ExifTool prerequisites without downloads; record missing prerequisites and offline validation constraints in `specs/002-interactive-pie-charts/quickstart.md`.

## Phase 2: Foundational Offline and Photo-Protection Gate

**Purpose**: Establish a safe local runtime before implementing or demonstrating any story.

- [ ] T002 Investigate supported Wails/WebView2 controls for diagnostic traffic, SmartScreen, crash reports, runtime installation, and external requests; document a concrete no-attempt configuration and its limitations in `specs/002-interactive-pie-charts/research.md`. If it cannot be established, stop and obtain user guidance.
- [ ] T003 [P] Apply the supported configuration identified in T002 to `main.go` and any directly required Wails options so the app uses a dedicated local WebView2 profile, reports a missing runtime without downloading, and does not initiate external traffic; stop if the existing stack cannot enforce the requirement.
- [ ] T004 [P] Add focused tests in `internal/analysis/scan_test.go` and `internal/metadata/exiftool_test.go` for locally available inputs, remote paths, and network-retrieval-only files or helper resources; use local test doubles rather than contacting a network host.
- [ ] T005 Implement the local-only checks exercised by T004 in `app.go`, `internal/analysis/scan.go`, and `internal/metadata/exiftool.go`: reject or report remote, unavailable, or cloud-only inputs and executables before retrieval, preserve photo contents, and surface selected-root and per-item failures.
- [ ] T006 Using an already isolated environment and monitoring that captures blocked attempts, validate startup, missing-runtime handling, ordinary shutdown, and a controlled WebView2 component crash with test data; record the results in `specs/002-interactive-pie-charts/quickstart.md`. If monitoring is unavailable or any external attempt occurs, leave this gate incomplete and stop.

**Checkpoint**: T001-T006 are complete only when the requested stack has a documented,
verified offline configuration. A firewall that merely blocks attempts is not a pass.
Per the user's direction, the chart stories may proceed while this checkpoint remains open.

## Phase 3: User Story 1 - Explore Proportions Interactively (P1, MVP)

**Goal**: Replace all eight bars with accessible, interactive pie charts.

**Independent test**: For a small known collection, verify all eight pies and their counts
and percentages, pointer and keyboard interactions, selection reset, cancellation, and
skipped-file reporting. Identify each chart's largest category within two minutes.

- [X] T007 [US1] Replace the bars in `frontend/src/components/DistributionChart.jsx` with Recharts pies and accessible legend controls; render known categories and positive-count Unknown proportionally, expose label/count/percentage on hover or focus, and implement pinned selection toggling without filtering. Preserve the constraints for `Distribution.kind`, `Distribution.categories`, `Distribution.categories.label`, `Distribution.categories.count`, `Distribution.categories.percentage`, `Distribution.unknownCount`, and `Distribution.denominator` in [data-model.md](./data-model.md#distribution), and `Chart Selection.pinned category` and `Chart Selection.transient pointer/focus emphasis` in [data-model.md](./data-model.md#chart-selection).
- [X] T008 [US1] Update `frontend/src/App.jsx` and `frontend/src/components/ShootingCharts.jsx` so every successful analysis resets all chart selections, including a repeat of the same folder, while cancellation or failure retains the previous results and selections.
- [X] T009 [US1] Update `frontend/src/App.css` for responsive pies, readable keyboard focus, and access to every legend entry without hiding labels or counts.
- [ ] T010 [US1] Perform the US1 independent walkthrough using `specs/002-interactive-pie-charts/quickstart.md` and record results there; if native interaction is unavailable, leave the task incomplete rather than claiming a pass.

## Phase 4: User Story 2 - Compare Focal-Length and Shutter-Speed Ranges (P2)

**Goal**: Group recorded measurements into the specified intervals without losing values.

**Independent test**: Check every boundary and representative fractional values in a small
known collection; verify exactly one range assignment per image and correct percentages.

- [X] T011 [P] [US2] Add focused boundary, fractional, invalid, and unknown focal-length checks in `internal/analysis/equipment_test.go` before changing aggregation.
- [X] T012 [P] [US2] Add focused boundary, recorded-fraction precision, invalid, and unknown shutter-speed checks in `internal/analysis/shooting_test.go` before changing aggregation.
- [X] T013 [P] [US2] After T011, group focal lengths before formatting in `internal/analysis/equipment.go`, preserving `Observation.focal length` in [data-model.md](./data-model.md#observation) and `Range Category.label` and interval boundaries in [data-model.md](./data-model.md#range-category).
- [X] T014 [P] [US2] After T012, group shutter durations before formatting in `internal/analysis/shooting.go`, preserving `Observation.shutter speed` in [data-model.md](./data-model.md#observation) and `Range Category.label` and interval boundaries in [data-model.md](./data-model.md#range-category); verify how recorded fractional exposures are represented rather than rounding nearby values.
- [X] T015 [US2] Run the focused Go aggregation tests for `internal/analysis/equipment_test.go` and `internal/analysis/shooting_test.go`, then record boundary and denominator results in `specs/002-interactive-pie-charts/quickstart.md`.

## Phase 5: User Story 3 - See Unknown Values Only When Relevant (P3)

**Goal**: Present missing metadata accurately without empty Unknown legend entries.

**Independent test**: Compare zero-, partial-, and all-unknown distributions and an empty
collection; verify Unknown visibility, counts, percentages, and the no-known-values message.

- [X] T016 [US3] Complete the zero-, partial-, and all-unknown states in `frontend/src/components/DistributionChart.jsx`, retaining the accessible text breakdown and preserving `Distribution.categories`, `Distribution.unknownCount`, and `Distribution.denominator` from [data-model.md](./data-model.md#distribution).
- [X] T017 [US3] Validate zero-, partial-, and all-unknown charts plus the empty state using `specs/002-interactive-pie-charts/quickstart.md`; record the observed legend and percentage results there.

## Phase 6: Polish and Cross-Cutting Validation

- [X] T018 [P] Update `README.md` to document the pie interactions, range grouping, local-only behavior, permitted WebView2 profile, and any verified runtime limitations without claiming unverified offline compliance.
- [X] T019 Run the offline Go tests and frontend production build specified in `specs/002-interactive-pie-charts/quickstart.md`; record failures or results there without downloading dependencies.
- [ ] T020 In the isolated monitored environment, complete `specs/002-interactive-pie-charts/quickstart.md` end-to-end: check connected and disconnected operation, unavailable network-backed inputs, a controlled component crash, zero external attempts, and unchanged test-photo hashes and paths. Record evidence or leave the release gate incomplete.

## Dependencies and Execution Order

- **Setup**: T001 precedes the remaining tasks.
- **Foundational**: T002 precedes T003 and T004; T003 and T004 may run in parallel.
  T005 follows T004; T006 follows T003 and T005. The user authorized chart work before
  T006; the offline checkpoint remains open.
- **US1**: T007 precedes T008 and T009; T010 follows T007-T009.
- **US2**: T011 and T012 may run in parallel. T013 follows T011, T014 follows T012, and
  T013 and T014 may run in parallel. T015 follows both implementations.
- **US3**: T016 follows US1's T007 because both use the shared chart; T017 follows T016.
- **Cross-cutting**: T018 may run after the relevant behavior is known. T019 follows code
  changes; T020 follows all stories and T019. Do not release or claim offline compliance
  unless T020 passes.

## Parallel Opportunities

- After T002, T003 (`main.go`) and T004 (Go test files) are independent.
- US1's frontend work and US2's Go aggregation work can proceed independently; US3 waits
  for US1's shared component. The offline checkpoint remains open.
- Within US2, T011 and T012 target separate test files; after their respective tests exist,
  T013 and T014 target separate implementation files.
- T018 can run alongside independent validation once its documented behavior is settled.

## Implementation Strategy

1. Complete setup and proceed with chart implementation as directed by the user.
2. Deliver US1 as the MVP and validate its chart interactions independently.
3. Add US2 range grouping and US3 unknown-state refinements; validate each story separately.
4. Keep unverified offline and photo-content checks open; do not claim they have passed.
