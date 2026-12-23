---
description: "Implementation tasks for Fujifilm photo statistics"
---

# Tasks: Analyze Photo Statistics

**Input**: Design documents in `specs/001-analyze-photo-statistics/`

**Prerequisites**: [plan.md](./plan.md), [spec.md](./spec.md), [research.md](./research.md),
[data-model.md](./data-model.md), [desktop-interface.md](./contracts/desktop-interface.md),
and [quickstart.md](./quickstart.md).

**Tests**: The specification and constitution require focused checks. Use Go's standard
`testing` package and one small-fixture desktop walkthrough; avoid broad test infrastructure.

**Organization**: Tasks are grouped into setup, shared foundation, prioritized user stories,
and final validation. Document modules, functions, interfaces, constraints, and failure
modes as they are implemented.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run alongside other marked tasks at the same dependency checkpoint without
  editing the same files or depending on incomplete work.
- **[Story]**: Identifies the user story served by the task.
- Paths are relative to the repository root unless linked to a design document.

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Initialize the desktop project without overwriting existing project documents.

- [ ] T001 Initialize a Wails v2.15.0 React starter in an empty staging directory and integrate its new files into `main.go`, `app.go`, `go.mod`, `wails.json`, and `frontend/` without overwriting existing files in `specs/`.
- [ ] T002 Pin the Wails v2 module and compatible React and Recharts 3.11.3 dependencies in `go.mod` and `frontend/package.json`; generate the corresponding `go.sum` and `frontend/package-lock.json`.
- [ ] T003 Check for ExifTool 13.70 and the small Fujifilm fixture set described in `specs/001-analyze-photo-statistics/quickstart.md`; document development prerequisites and how missing dependencies are obtained in `README.md`, and surface any unavailable prerequisite before real-file validation.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Establish shared in-memory data, read-only metadata access, and folder traversal.

- [ ] T004 [P] Define and validate image observations in `internal/metadata/observation.go` using [Image Observation.path](./data-model.md#image-observation), [Image Observation.format](./data-model.md#image-observation), [Image Observation.manufacturer](./data-model.md#image-observation), [Image Observation.camera](./data-model.md#image-observation), [Image Observation.lens](./data-model.md#image-observation), [Image Observation.aperture](./data-model.md#image-observation), [Image Observation.focalLength](./data-model.md#image-observation), [Image Observation.iso](./data-model.md#image-observation), [Image Observation.shutterSpeed](./data-model.md#image-observation), and [Image Observation.captureMonth](./data-model.md#image-observation).
- [ ] T005 [P] Define collection results, distributions, and issues in `internal/analysis/model.go` using [Collection Analysis.selectedFolder](./data-model.md#collection-analysis), [Collection Analysis.status](./data-model.md#collection-analysis), [Collection Analysis.inspectedCount](./data-model.md#collection-analysis), [Collection Analysis.issues](./data-model.md#collection-analysis), [Collection Analysis.distributions](./data-model.md#collection-analysis), [Distribution.kind](./data-model.md#distribution), [Distribution.categories](./data-model.md#distribution), [Distribution.unknownCount](./data-model.md#distribution), [Distribution.denominator](./data-model.md#distribution), [Analysis Issue.path](./data-model.md#analysis-issue), [Analysis Issue.kind](./data-model.md#analysis-issue), and [Analysis Issue.message](./data-model.md#analysis-issue).
- [ ] T006 [P] Write focused standard-library tests in `internal/metadata/exiftool_test.go` for metadata mapping, missing values, read-only invocation arguments, and a missing or failing ExifTool executable.
- [ ] T007 [P] Write focused standard-library tests in `internal/analysis/scan_test.go` for nested folders, Fujifilm JPEG eligibility, skipped formats, unreadable items, and no-follow folder links.
- [ ] T008 Implement the read-only ExifTool adapter in `internal/metadata/exiftool.go`: use `os/exec` without a shell, disable automatic configuration, read structured metadata for RAF/JPEG, handle Unicode paths, and surface invocation and parsing failures.
- [ ] T009 Implement read-only folder traversal and image classification in `internal/analysis/scan.go`, consuming `internal/metadata/exiftool.go`; distinguish inaccessible selected roots from descendant issues, preserve issue paths and reasons, and do not follow folder links.

**Checkpoint**: Shared observations and issues are available from a folder without writing
user data; T006-T007 pass once T008-T009 are implemented.

---

## Phase 3: User Story 1 - Explore a photo collection (Priority: P1) MVP

**Goal**: Select a Fujifilm photo folder and inspect aperture, focal length, lens, and camera
distributions.

**Independent Test**: Select a small folder with at least two Fujifilm RAF and two
Fujifilm-camera JPEG files with known metadata; compare the four charts, counts, percentages,
unknowns, and inspected total with the known values.

### Tests for User Story 1

- [ ] T010 [P] [US1] Write focused aggregation tests in `internal/analysis/equipment_test.go` for equivalent values, unknown values, separate RAW/JPEG counts, and percentages against the inspected total.

### Implementation for User Story 1

- [ ] T011 [P] [US1] Create a reusable Recharts distribution view in `frontend/src/components/DistributionChart.jsx` with readable labels, counts, percentages, unknown count, accessible text equivalents, and a no-known-values state.
- [ ] T012 [US1] Implement aperture, focal length, lens, and camera normalization and distributions in `internal/analysis/equipment.go`, enforcing [Distribution.kind](./data-model.md#distribution), [Distribution.categories](./data-model.md#distribution), [Distribution.unknownCount](./data-model.md#distribution), and [Distribution.denominator](./data-model.md#distribution).
- [ ] T013 [US1] Implement Wails `SelectFolder` and `AnalyzeFolder` bindings in `app.go` and connect `internal/analysis/scan.go` and `internal/analysis/equipment.go`; preserve cancel, root-error, and successful replacement behavior specified in `specs/001-analyze-photo-statistics/contracts/desktop-interface.md`.
- [ ] T014 [US1] Build the simple folder-selection and equipment dashboard in `frontend/src/App.jsx` and `frontend/src/App.css`, using `frontend/src/components/DistributionChart.jsx`; show supported formats, selected folder, inspected count, progress, and the folder-link policy, and prevent overlapping analyses.

**Checkpoint**: The P1 journey works with the small Fujifilm fixture set without the later
chart or issue-detail views.

---

## Phase 4: User Story 2 - Discover further shooting patterns (Priority: P2)

**Goal**: Add ISO, shutter speed, capture month, and format distributions.

**Independent Test**: Feed known Fujifilm observations to the additional distributions and
compare their counts and percentages; verify the four new charts in the dashboard.

### Tests for User Story 2

- [ ] T015 [P] [US2] Write focused tests in `internal/analysis/shooting_test.go` for ISO, shutter speed, recorded capture month, format, unknowns, and percentage calculations.

### Implementation for User Story 2

- [ ] T016 [P] [US2] Create the additional-chart group in `frontend/src/components/ShootingCharts.jsx`, reusing `frontend/src/components/DistributionChart.jsx` for ISO, shutter speed, capture month, and format.
- [ ] T017 [US2] Implement the four additional distributions in `internal/analysis/shooting.go` using [Image Observation.iso](./data-model.md#image-observation), [Image Observation.shutterSpeed](./data-model.md#image-observation), [Image Observation.captureMonth](./data-model.md#image-observation), [Image Observation.format](./data-model.md#image-observation), and the [Distribution.kind](./data-model.md#distribution), [Distribution.categories](./data-model.md#distribution), [Distribution.unknownCount](./data-model.md#distribution), and [Distribution.denominator](./data-model.md#distribution) rules.
- [ ] T018 [US2] Add the new distributions to analysis results in `app.go` and render `frontend/src/components/ShootingCharts.jsx` from `frontend/src/App.jsx` without changing the existing equipment results.

**Checkpoint**: All eight distributions can be checked against the same small collection.

---

## Phase 5: User Story 3 - Understand incomplete results (Priority: P3)

**Goal**: Make skipped, unreadable, incomplete, empty, and error states understandable.

**Independent Test**: Analyze examples with missing chart metadata, an unreadable image,
an inaccessible subfolder, an unverified JPEG, and a non-Fujifilm JPEG; check the displayed
unknowns, issue categories, affected paths, partial results, and cancellation behavior.

### Tests for User Story 3

- [ ] T019 [P] [US3] Write focused error-reporting tests in `internal/analysis/issues_test.go` for an inaccessible root or descendant, unverified and non-Fujifilm JPEGs, and unreadable files.

### Implementation for User Story 3

- [ ] T020 [P] [US3] Create issue summaries and affected-path details in `frontend/src/components/AnalysisIssues.jsx`, using the categories in [Analysis Issue.kind](./data-model.md#analysis-issue), [Analysis Issue.path](./data-model.md#analysis-issue), and [Analysis Issue.message](./data-model.md#analysis-issue).
- [ ] T021 [US3] Complete issue and failure propagation in `internal/analysis/scan.go` and `app.go`, including missing ExifTool, inaccessible roots, partial results, and the [Collection Analysis.issues](./data-model.md#collection-analysis) and [Collection Analysis.status](./data-model.md#collection-analysis) rules.
- [ ] T022 [US3] Integrate `frontend/src/components/AnalysisIssues.jsx` into `frontend/src/App.jsx`; show separate issue counts and paths, distinguish incomplete, empty, and failed states, retain previous results on cancellation or root failure, and show unknown metadata without fabricated values.

**Checkpoint**: Incomplete results and failures are visible while accessible images remain
usable; the focused issue tests pass.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Finish packaging, documentation, and proportionate end-to-end validation.

- [ ] T023 Implement Windows packaging in `scripts/package-windows.ps1` and `wails.json` so the release includes the official ExifTool executable, its `exiftool_files` companion directory, and required license notices; do not download it at application runtime.
- [ ] T024 Review and complete module, function, interface, and failure-mode documentation in `app.go`, `internal/analysis/`, `internal/metadata/`, and `frontend/src/`; update setup, supported formats, privacy, and run instructions in `README.md`.
- [ ] T025 Run `go test ./...`, `npm --prefix frontend run build`, and the small-fixture walkthrough in `specs/001-analyze-photo-statistics/quickstart.md`; verify chart values, Unicode paths, user-facing errors, and unchanged fixture hashes and modification times, and record any blocker in `specs/001-analyze-photo-statistics/quickstart.md`.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup**: T001 precedes T002; T003 checks external prerequisites and fixture availability.
- **Foundation**: T004 and T005 can run together after setup; T006 and T007 can then be
  written together. T008 follows T004 and T006; T009 follows T005, T007, and T008.
- **US1**: Starts after the foundation. T010 and T011 can run together; T012 follows T010,
  T013 follows T009 and T012, and T014 follows T011 and T013.
- **US2**: Uses the shared analysis and chart from US1. T015 and T016 can run together;
  T017 follows T015, and T018 follows T016-T017 and US1.
- **US3**: Uses the shared analysis and dashboard from US1. T019 and T020 can run together;
  T021 follows T019 and T022 follows T020-T021 and US1. Coordinate T018, T021, and T022
  sequentially where they edit `app.go` or `frontend/src/App.jsx`.
- **Polish**: T023-T025 follow the desired story implementations; T025 follows T023-T024.

### User Story Dependencies

- **US1 (P1)**: Foundation only; delivers the MVP.
- **US2 (P2)**: Reuses US1's analysis and chart; its distributions can be tested independently.
- **US3 (P3)**: Reuses US1's analysis and dashboard; issue behavior can be tested independently.
- US2 and US3 do not depend on one another, but shared-file integration must be coordinated.

### Within Each User Story

- Write the focused tests before their corresponding implementation and verify they fail for
  the intended reason; then implement and rerun them.
- Complete the backend or component tasks before integrating their results into the dashboard.
- Keep each story independently verifiable using its stated test criterion.

### Parallel Opportunities

- T004 and T005 define separate shared model files; T006 and T007 write separate focused tests.
- After the foundation, T010 and T011 address separate US1 backend tests and UI files.
- After US1, T015 and T016 can run together; T019 and T020 can also run together. Avoid
  concurrent edits to `app.go`, `frontend/src/App.jsx`, or other shared files.

---

## Parallel Example: User Story 1

- T010: Write equipment aggregation tests in `internal/analysis/equipment_test.go`.
- T011: Create the reusable chart in `frontend/src/components/DistributionChart.jsx`.

## Parallel Example: User Story 2

- T015: Write shooting-distribution tests in `internal/analysis/shooting_test.go`.
- T016: Create `frontend/src/components/ShootingCharts.jsx`.

## Parallel Example: User Story 3

- T019: Write issue-reporting tests in `internal/analysis/issues_test.go`.
- T020: Create `frontend/src/components/AnalysisIssues.jsx`.

---

## Implementation Strategy

### MVP First

1. Complete setup and foundation.
2. Complete US1 and validate its four charts against the small Fujifilm fixture set.
3. Stop at this checkpoint for an independently usable MVP.

### Incremental Delivery

1. Add US2 and independently verify the four additional charts.
2. Add US3 and independently verify incomplete and error states.
3. Complete packaging, documentation, and the focused quickstart walkthrough.

## Notes

- Do not add a database, online service, upload, or account system.
- Never invoke ExifTool in write mode or silently substitute empty results on failure.
- All fixture images remain local; use test copies and do not commit personal photographs.
