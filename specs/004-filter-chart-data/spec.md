# Feature Specification: Filter Chart Data

**Feature Branch**: `004-isolating-stats` (existing branch; no branch hook configured)

**Created**: 2026-12-25

**Status**: Draft

**Input**: The user can select any pie chart section to filter the other charts to photos
with the selected characteristic.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Explore a photo subset (Priority: P1)

A photographer selects a chart category to see how the photos in that category are distributed
across the other statistics.

**Why this priority**: Relating shooting characteristics across charts is the feature's core value.

**Independent Test**: Analyze a small collection with known ISO, camera, and other metadata.
Select an ISO range and compare each other chart's counts and percentages with only the files
in that range.

**Acceptance Scenarios**:

1. **Given** a collection containing photos inside and outside the "Up to 100" ISO range,
   **When** the user selects that slice, **Then** every other chart and its table shows counts
   and percentages for only the photos in that range.
2. **Given** a selected category, **When** the filtered results appear, **Then** the active
   characteristic and the matching and total image counts are visible, and the originating
   chart remains available with its full-collection distribution and selected category.
3. **Given** a chart with a positive Unknown category, **When** the user selects Unknown,
   **Then** the other charts describe only photos with unknown values for that characteristic.
4. **Given** an unselected category, **When** the user activates its legend entry by
   keyboard, **Then** the same filtering behavior is available without a pointer.

---

### User Story 2 - Change or clear the filter (Priority: P2)

A photographer can replace a selection or return to the complete collection without repeating
the image analysis.

**Why this priority**: Users must be able to explore different subsets and undo filtering.

**Independent Test**: Select a category, replace it with a category on another chart, and
clear the new filter; compare displayed results with the corresponding subsets and original
collection.

**Acceptance Scenarios**:

1. **Given** an active filter, **When** the user selects another visible category, **Then**
   it replaces the previous filter and the other charts describe the new category across the
   complete inspected collection, rather than combining the two filters.
2. **Given** an active filter, **When** the user selects its category again or uses a clear
   filter control, **Then** the filter is removed and all charts and tables return to their
   full-collection statistics.
3. **Given** a filter is active, **When** a new folder is analyzed successfully, **Then**
   the filter is cleared and the new collection is displayed unfiltered.
4. **Given** a filter is active, **When** folder selection is cancelled or analysis fails,
   **Then** the prior collection and its filter remain visible and any failure is reported.

### Edge Cases

- Each inspected image file counts separately, including RAW and JPEG counterparts; skipped
  and unreadable files remain excluded and their existing reports remain available.
- ISO, focal length, and shutter speed selections include every value in the selected existing
  range, using its exact boundaries; they do not mean only the number printed in the label.
- Unknown is selectable when its count is positive and is absent when its count is zero.
  A filtered chart with only unknown values shows Unknown as 100% and the existing no-known-data
  message.
- A single matching image is a valid subset. Categories absent from that subset have no slice
  or legend entry in filtered charts.
- Filtered chart percentages use the number of matching inspected files as their denominator,
  including files with unknown metadata for the chart being displayed. Display rounding may
  cause percentages not to sum exactly to 100%.
- Hovering or focusing a category shows its details but does not apply or change a filter.
- If no inspectable files are available, the existing empty state is shown without a filter.
- When a requested filter update cannot be completed, the application reports the failure and
  retains the last consistently displayed results and filter rather than presenting partial
  results as successful.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Users MUST be able to select any positive-count pie category, including Unknown,
  by clicking its slice or activating its legend entry with a pointer or keyboard.
- **FR-002**: Selecting a category MUST establish one active filter over the complete
  inspected collection, matching the same category identity and existing grouping rules used
  by its chart. Unknown MUST match only images with no usable value for that characteristic.
- **FR-003**: The application MUST recalculate every other chart and its table from the
  matching images, using the matching image count as each filtered chart's denominator.
  The selected chart MUST retain its complete-collection distribution and indicate the
  selected category.
- **FR-004**: The active filter's chart, category, matching image count, and complete
  inspected-image count MUST be visible. The active state MUST be available to assistive
  technology.
- **FR-005**: Selecting another visible category MUST replace the active filter. Selecting
  the active category again or using a clear filter control MUST remove it and restore the
  complete-collection statistics. Multiple simultaneous filters are outside this feature.
- **FR-006**: Filter changes and clearing MUST use the already analyzed collection without
  rereading photo files. New analysis results MUST replace the previous collection and clear
  the filter; cancelled or failed analysis MUST preserve the prior collection and filter.
- **FR-007**: Filtered charts MUST retain existing category grouping, labels, Unknown
  handling, hover details, keyboard access, and independent table sorting. Sorting or hovering
  MUST NOT change the active filter or the underlying image collection.
- **FR-008**: The application MUST preserve existing skipped-file reports and distinguish
  the matching subset count from the total inspected collection count.
- **FR-009**: The application MUST report filter-update failures without showing a mixture of
  old and new filter results as a completed update.
- **FR-010**: Filtering MUST NOT modify photo contents or metadata, move, rename, create, or
  delete photo files, or upload photos or their metadata. It MUST work without an internet
  connection and introduce no online service, upload, download, or network dependency.

### Key Entities *(include if feature involves data)*

- **Inspected image**: One eligible readable image file and its available recorded metadata.
- **Active filter**: The originating chart and selected category, including Unknown or an
  existing measurement range; at most one is active.
- **Matching subset**: The inspected images belonging to the active category, used to
  calculate the other charts.
- **Distribution**: Counts and percentages for a statistic over either the full collection
  or the matching subset, with missing values accounted for as Unknown.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In a known collection, selecting a positive category from each available chart
  yields correct counts and percentages in every other chart, including Unknown, for 100% of
  checked cases.
- **SC-002**: In focused checks, 100% of selected ISO, focal-length, and shutter-speed
  boundary values are assigned to the same ranges as in the unfiltered charts.
- **SC-003**: In a walkthrough, a user can apply a filter, identify the matching count, and
  restore the full collection in at most 30 seconds after initial analysis.
- **SC-004**: Replacing and clearing a filter restores the expected full-collection or new
  subset counts in all charts in 100% of checked cases, without another photo-file read.
- **SC-005**: A local offline walkthrough can apply, replace, and clear a filter using both
  pointer and keyboard; inspected test photos' paths, contents, and embedded metadata remain
  unchanged.

## Assumptions

- Only one chart category is active at a time; a new selection replaces the old one.
- The source chart remains unfiltered so its selected category and alternatives remain visible;
  all other charts show the matching subset. A new selection on another chart is evaluated
  against the original inspected collection, even though its displayed count was filtered.
- Filtered results use the metadata from the most recent successful analysis; discovering
  changes on disk requires a new analysis.
- The feature retains the existing single-user, local workflow, available chart types,
  supported photo formats, and chart-range boundaries. It does not add photo editing,
  persistent filters, or multi-category filtering.
- The application has a local runtime profile; existing runtime-wide offline compliance is
  unverified. This feature adds no network interaction.
