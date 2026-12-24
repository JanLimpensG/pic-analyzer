---
description: "Implementation tasks for multi-brand photo analysis"
---

# Tasks: Multi-Brand Photo Analysis

**Input**: [spec.md](./spec.md), [plan.md](./plan.md), [research.md](./research.md),
[data-model.md](./data-model.md), [desktop-interface.md](./contracts/desktop-interface.md),
and [quickstart.md](./quickstart.md).

**Tests**: The specification explicitly requests focused synthetic and local-sample checks.
Do not install packages, download fixtures, upload photo data, or modify the user's photos.
The user authorized proceeding without the previous feature's unresolved offline gate; do not
claim that runtime-wide offline behavior or upload prevention is verified without evidence.

**Format**: `[P]` means work on separate files with no dependencies on another unfinished
parallel task. `[US1]`, `[US2]`, and `[US3]` identify the corresponding user stories.

## Phase 1: Setup

**Purpose**: Verify the existing local prerequisites; no project or dependency initialization
is needed.

- [X] T001 Verify cached Go 1.25, frontend dependencies, local ExifTool, and the authorized `G:\test-pics` sample types without downloads; record availability and any blockers in `specs/003-multi-brand-analysis/quickstart.md`.

## Phase 2: Foundational

**Purpose**: Establish camera-manufacturer normalization shared by eligibility and the brand
chart.

- [X] T002 Add focused manufacturer-normalization checks in `internal/analysis/scan_test.go` for case and whitespace, the observed Olympus make, Panasonic/Lumix aliases, unknown makes, and missing makes before implementing the shared mapping.
- [X] T003 Implement a shared, explicit supported-camera-manufacturer normalization helper in `internal/analysis/scan.go`, preserving `Inspected Image.cameraManufacturer` in [data-model.md](./data-model.md#inspected-image) without inferring a missing make.

**Checkpoint**: T001-T003 complete before the story implementations.

## Phase 3: User Story 1 - Analyze a mixed-brand collection (P1, MVP)

**Goal**: Analyze the specified RAW and JPEG formats together while retaining existing
statistics, error reporting, and photo protection.

**Independent Test**: Check a known mixed-format collection and the local Fujifilm, Olympus,
and Lumix samples; verify counts and issues, and distinguish real-file coverage from
synthetic Sony, Nikon, and unavailable JPEG coverage.

### Focused tests

- [X] T004 [P] [US1] Add focused fake-reader cases in `internal/analysis/scan_test.go` for all supported extensions and JPEG makes, missing and conflicting makes, RAW/JPEG counted separately, unsupported and unreadable files, and case-insensitive extensions; run them before changing the scan.
- [X] T005 [P] [US1] Add focused structured-output cases in `internal/metadata/exiftool_test.go` for actual versus requested file types, batch error isolation, and preserved rational exposure; use synthetic records for unavailable formats and do not claim real-camera compatibility.
- [X] T006 [P] [US1] Extend the opt-in local-sample checks in `internal/analysis/realdata_test.go` to cover the available RAF, JPEG, ORF, and RW2 samples and mixed-format batch reads, with path/content fingerprints and no assumptions that every lens field is present.

### Implementation

- [X] T007 [P] [US1] Update `internal/metadata/exiftool.go` to validate actual RAW/JPEG types against the requested extension using verified aliases where applicable, preserve structured output, batch matching, per-image failures, and exact rational exposures, and keep `Inspected Image.path`, `Inspected Image.format`, and `Inspected Image.shootingValues` consistent with [data-model.md](./data-model.md#inspected-image). Existing exact-type validation passed the focused checks; no aliases were assumed.
- [X] T008 [US1] Update `internal/analysis/scan.go` to discover the requested types, apply T003's mapping, preserve missing-make RAW images, and report missing/unsupported JPEG makes and conflicting RAW makes; preserve `Inspected Image.format` and `Inspected Image.cameraManufacturer` in [data-model.md](./data-model.md#inspected-image) and `Issue` in [data-model.md](./data-model.md#issue).
- [X] T009 [US1] Update supported-format and empty-state wording in `frontend/src/App.jsx` and issue labels in `frontend/src/components/AnalysisIssues.jsx` to reflect all five brands and show RAW make conflicts without hiding existing issues.
- [X] T010 [US1] Run the focused Go checks and the authorized local-sample scan from `specs/003-multi-brand-analysis/quickstart.md`, comparing complete photo path/hash sets before and after even on failure; record per-format counts, failures, and real versus synthetic coverage in that file without publishing image metadata.

**Checkpoint**: US1 works independently; no missing real Sony/Nikon sample is described as a
passed real-file check.

## Phase 4: User Story 2 - Compare camera and lens brands (P2)

**Goal**: Add a camera-brand pie and correctly identify camera and lens manufacturers.

**Independent Test**: Verify a known mixed-brand distribution, same-named models from
different makers, a third-party lens, and missing manufacturer/model states.

### Focused tests

- [X] T011 [P] [US2] Add focused lens-make decoding checks to `internal/metadata/exiftool_test.go`, including recorded third-party lens make and absent lens make without camera-brand substitution.
- [X] T012 [P] [US2] Add focused camera-brand denominator, Unknown, camera/lens identity, duplicate-brand-label, and missing-model cases to `internal/analysis/equipment_test.go` before changing aggregation.

### Implementation

- [X] T013 [US2] Extend `internal/metadata/observation.go` and `internal/metadata/exiftool.go` to carry separately recorded lens make and camera/lens models, preserving `Inspected Image.cameraModel`, `Inspected Image.lensManufacturer`, and `Inspected Image.lensModel` in [data-model.md](./data-model.md#inspected-image).
- [X] T014 [US2] Update equipment grouping and add the camera-brand distribution in `internal/analysis/equipment.go` and, only if needed for distinct category identities, `internal/analysis/model.go`; preserve `Equipment Category` in [data-model.md](./data-model.md#equipment-category) and `Distribution.kind`, `Distribution.categories`, `Distribution.categories.label`, `Distribution.categories.count`, `Distribution.categories.percentage`, `Distribution.unknownCount`, and `Distribution.denominator` in [data-model.md](./data-model.md#distribution).
- [X] T015 [US2] Wire the new `cameraBrand` distribution through `app.go` and `frontend/src/App.jsx`, retaining the existing eight distributions, collection reset, and shared pie interactions.
- [X] T016 [US2] Run the focused metadata/aggregation tests and a synthetic browser check for the new pie, distinct equipment labels, positive/zero Unknown, and selection behavior; record results in `specs/003-multi-brand-analysis/quickstart.md`.

**Checkpoint**: The ninth chart and manufacturer-aware equipment labels are independently
verifiable without changing existing range boundaries.

## Phase 5: User Story 3 - Sort chart tables (P3)

**Goal**: Make every chart table independently sortable and initially order it by descending
unrounded share.

**Independent Test**: With synthetic chart data containing ties and positive Unknown, sort
all columns in both directions by pointer and keyboard while verifying pie and selection
stability, independent tables, and reset/preservation behavior.

### Focused validation and implementation

- [X] T017 [US3] Before implementing sorting, exercise the current table with synthetic data and record its baseline limitations and the focused interaction cases from `specs/003-multi-brand-analysis/quickstart.md`; use existing browser tools rather than introducing a test framework.
- [X] T018 [US3] Implement per-chart table sorting in `frontend/src/components/DistributionChart.jsx` and the needed header/focus styling in `frontend/src/App.css`, preserving `Table Ordering.column` and `Table Ordering.direction` in [data-model.md](./data-model.md#table-ordering) and `Distribution.categories.percentage` and `Distribution.unknownCount` in [data-model.md](./data-model.md#distribution); expose visible sort direction and `aria-sort` without mutating pie/legend order.
- [X] T019 [US3] Run the synthetic browser walkthrough in `specs/003-multi-brand-analysis/quickstart.md` for all sort columns and directions, unrounded values, ties, Unknown, keyboard access, chart selection, independent tables, and successful/cancelled/failed analysis; record results there.

**Checkpoint**: All chart tables meet the same sorting and accessibility contract.

## Phase 6: Polish & Cross-Cutting Validation

- [X] T020 [P] Update `README.md` for supported camera formats, brand and lens labels, table sorting, local samples, and the existing unverified runtime-offline limitation.
- [X] T021 Run cached-dependency Go tests and frontend production build specified in `specs/003-multi-brand-analysis/quickstart.md`; document results and any build warnings there without downloading dependencies.
- [ ] T022 Perform the native desktop walkthrough and local photo path/hash comparison in `specs/003-multi-brand-analysis/quickstart.md` without overwriting the existing packaged executable; leave this task incomplete and record why if the desktop walkthrough is unavailable.
- [ ] T023 Verify photo-upload/runtime-write behavior only in a suitable already-available monitored environment and record evidence in `specs/003-multi-brand-analysis/quickstart.md`; if monitoring is unavailable, leave this task incomplete and explicitly report that hashes alone do not prove no uploads or writes.

## Dependencies & Execution Order

### Phase and story dependencies

- Setup T001 precedes the foundation; T003 follows T002.
- US1 follows the foundation. T004-T006 are independent test-file work; T007 follows T005,
  T008 follows T003 and T004, and T009 follows T008. T010 follows T006-T009.
- US2 follows the foundation and US1's scan/metadata integration for end-to-end testing.
  T011 and T012 are independent; T013 follows T011, T014 follows T012 and T013, T015 follows
  T014 and T009, and T016 follows T013-T015.
- US3 can be implemented independently after the foundation using synthetic existing
  distributions. T017 precedes T018, and T019 follows T018. Run the final cross-story
  walkthrough after T015 so the brand table is included.
- T020 follows the relevant user-visible changes; T021 follows all code changes. T022 follows
  T015, T019, and T021. T023 follows the relevant runtime implementation and requires an
  already suitable monitored environment; it does not block the earlier authorized work.

### Parallel opportunities

- T004, T005, and T006 touch distinct test files after the foundation is complete.
- T011 and T012 touch distinct test files; T017-T018 can proceed separately from backend
  work when there is no shared-file overlap.
- T020 can run alongside independent validation after behavior is settled. Do not parallelize
  tasks editing the same files or record a validation as passed before its prerequisites.

## Implementation Strategy

1. Complete setup and shared normalization, then deliver US1 as the MVP and validate its
   local samples and synthetic unsupported-format cases.
2. Deliver US2's brand chart and correct camera/lens identity, then US3's accessible table
   sorting; each has its own focused check.
3. Finish documentation and cached builds; report unverified native interaction, unavailable
   real-camera samples, and upload/offline monitoring honestly rather than treating them as
   successful validations.
