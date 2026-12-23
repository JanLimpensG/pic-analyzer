# Feature Specification: Interactive Pie Charts

**Feature Branch**: Not applicable; no branch hook is configured

**Created**: 2026-12-23

**Status**: Draft

**Input**: Replace the existing bar charts with interactive pie charts, group focal lengths
and shutter speeds into ranges, and omit Unknown from a chart legend when its count is zero.

## Clarifications

### Session 2026-12-23

- User-provided clarification: Read-only means that the contents of the user's photos
  must not change.
- User-provided clarification: The entire application runs offline, with no online
  interactions or file uploads or downloads.
- Planning clarification: Keep Wails and allow its WebView2 profile files. Operating-system
  access timestamps may change when files are read.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Explore proportions interactively (Priority: P1)

A photographer views each statistic as a pie chart and inspects a slice to understand its
share of the selected collection.

**Why this priority**: Pie charts and interaction are the central requested change.

**Independent Test**: Analyze a small collection with known categories, interact with slices
and their legend entries using a pointer and keyboard, and compare the displayed counts and
percentages with the collection.

**Acceptance Scenarios**:

1. **Given** a collection with inspectable images, **When** results are displayed, **Then**
   aperture, focal length, lens, camera, ISO, shutter speed, capture month, and format are
   each presented as pie charts instead of bar charts.
2. **Given** a pie chart with multiple nonempty categories and no pinned selection, **When**
   the user hovers over a slice or focuses its legend entry, **Then** that category is
   emphasized and its label, image count, and percentage are shown.
3. **Given** a slice or its legend entry, **When** the user clicks it or activates the focused
   legend entry with Enter or Space, **Then** it remains emphasized and its details remain
   visible until selected again or another category is selected.
4. **Given** a category is selected, **When** the user selects another category, **Then** the
   new category replaces the previous selection without filtering or changing the collection.
5. **Given** a selected category, **When** the user analyzes another folder, **Then** the
   old selection is cleared and the charts show only the new collection.
6. **Given** a collection with skipped files, **When** its charts are displayed and used,
   **Then** skipped-file reporting remains available and the photo contents remain unchanged.
7. **Given** a locally available collection and no network connection, **When** the user
   starts the application, analyzes the collection, and interacts with its charts, **Then**
   those operations work without an online interaction or file upload or download.

---

### User Story 2 - Compare focal length and shutter speed ranges (Priority: P2)

A photographer compares groups of focal lengths and shutter speeds instead of a separate
slice for every individual value.

**Why this priority**: Grouped ranges make photographic patterns easier to see.

**Independent Test**: Analyze images with known focal lengths and shutter speeds on both sides
of range boundaries, then compare the two charts with the expected group counts.

**Acceptance Scenarios**:

1. **Given** images taken at 15 mm, 15.5 mm, 16 mm, and 20 mm, **When** focal lengths are
   charted, **Then** 15 mm is in the up-to-15 mm range and the other three are in the over-15
   through 20 mm range.
2. **Given** images taken at 1/1000, 1/500, and 1/250 second, **When** shutter speeds are
   charted, **Then** each is counted in exactly one of the specified shutter-speed ranges.
3. **Given** a positive value above the last finite focal-length boundary or a shutter speed
   longer than one second, **When** results are displayed, **Then** it is included in the
   corresponding open-ended range.

---

### User Story 3 - See unknown values only when relevant (Priority: P3)

A photographer can distinguish missing metadata without seeing an empty Unknown item in
every chart legend.

**Why this priority**: A concise legend makes the charts easier to read without hiding missing
metadata.

**Independent Test**: Compare charts whose known and unknown metadata counts are known,
including one with no unknown values and one with only unknown values.

**Acceptance Scenarios**:

1. **Given** a metadata chart with no unknown values, **When** the legend is shown, **Then**
   it contains no Unknown entry or zero-size Unknown slice.
2. **Given** a metadata chart with one or more unknown values, **When** it is shown, **Then**
   Unknown appears as a slice and legend entry with the correct count and percentage.
3. **Given** every inspected image lacks a chart's metadata, **When** the chart is shown,
   **Then** the user sees Unknown as 100% and a message that no known values are available.
4. **Given** no inspectable images, **When** results are shown, **Then** the user sees the
   existing empty state rather than a misleading pie chart.

### Edge Cases

- Each valid value at a range boundary belongs to exactly one range; fractional focal
  lengths between whole-millimeter boundaries are not dropped or rounded into another range.
- Missing, zero, negative, or otherwise unusable focal length or shutter speed is Unknown;
  no value is invented.
- A single nonempty category is displayed as 100%; categories with no images have no slice
  or legend entry.
- Percentages use all inspected images, including those with unknown values, as the
  denominator. Display rounding may make visible percentages total slightly above or below
  100%.
- A chart with many categories retains access to every label, count, and percentage; no
  categories are silently combined or omitted.
- Changing the selected folder replaces the chart data and clears any prior chart selection.
- Startup, analysis, chart interaction, errors, and shutdown must not change photo contents
  or intentionally modify other user data, including through components the application
  launches or uses. Operating-system-maintained access timestamps may change.
- A folder or image that requires network access is not read; the user is informed that it
  is unavailable for offline analysis.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The application MUST replace all eight existing statistics bar charts with
  separate pie charts for aperture, focal length, lens, camera, ISO, shutter speed, capture
  month and year, and RAW versus JPEG format.
- **FR-002**: Each nonempty pie category MUST have a distinct legend entry with a readable
  label. Slice size MUST be proportional to its image count, and its displayed percentage
  MUST use the inspected-image total for that collection as the denominator.
- **FR-003**: When no category is selected, hovering a slice or focusing its legend entry MUST
  emphasize that category and reveal its label, count, and percentage. Clicking a slice or
  legend entry, or activating a focused legend entry with Enter or Space, MUST toggle
  persistent emphasis and details; selecting a different category MUST replace the previous
  selection. A selection remains visible until toggled off or replaced.
- **FR-004**: Pie interactions MUST NOT filter the image collection, change image counts,
  navigate away, or modify photo contents or other user data.
- **FR-005**: The focal-length chart MUST group positive recorded millimeter values into
  these ranges: up to 15; over 15 through 20; over 20 through 24; over 24 through 35; over
  35 through 50; over 50 through 70; over 70 through 100; over 100 through 200; over 200
  through 400; and over 400. Each stated upper boundary is included in its range.
- **FR-006**: The shutter-speed chart MUST group positive recorded durations into these
  ranges: 1/1000 second or faster; slower than 1/1000 through 1/500; slower than 1/500
  through 1/250; slower than 1/250 through 1/125; slower than 1/125 through 1/60; slower
  than 1/60 through 1/30; slower than 1/30 through one second; and longer than one second.
  Each stated slower boundary is included in its range.
- **FR-007**: Range labels MUST show units and the actual inclusive or exclusive boundaries,
  and every valid positive focal length and shutter duration MUST map to exactly one range.
- **FR-008**: Each inspected image MUST contribute exactly once per chart, either to its
  recorded category or to Unknown. Missing, invalid, zero, or negative focal lengths and
  shutter speeds MUST be counted as Unknown.
- **FR-009**: An Unknown slice and legend entry MUST be shown only when that chart's unknown
  count is greater than zero; when shown, their count and percentage MUST include all
  inspected images missing usable metadata for that chart.
- **FR-010**: The application MUST retain a readable text breakdown of labels, counts, and
  percentages, including access without a pointer. The existing separate breakdown MAY
  retain an Unknown row with count zero even though the pie legend omits it.
- **FR-011**: When no inspectable images exist, the application MUST show the existing empty
  state. When a chart has no known values but has unknown values, it MUST show Unknown as
  100% and clearly state that no known values are available.
- **FR-012**: The application MUST preserve existing single-user, local, read-only analysis,
  supported Fujifilm formats, skipped-file reporting, and folder-selection behavior.
- **FR-013**: Replacing the analyzed collection MUST clear chart selections and display
  distributions for the newly selected collection only.
- **FR-014**: The application and components it launches or uses MUST NOT modify photo
  file contents, including embedded metadata, or create, move, rename, or delete photo files.
  They MUST NOT intentionally modify other user data. WebView2 profile files are permitted;
  operating-system-maintained access timestamps may change when files are read. Analysis
  and chart-selection state MUST remain in memory.
- **FR-015**: The entire application MUST work offline. The application and components it
  launches or uses MUST NOT initiate external network communications, upload or download
  files or other data, check for updates, send telemetry, or load online resources, even when
  a network connection is available. Images MUST be available locally without network
  retrieval; unavailable folders or files MUST be reported to the user.

### Key Entities *(include if feature involves data)*

- **Chart distribution**: A statistic over the inspected image collection, with nonempty
  categories, counts, percentages, and any unknown values.
- **Range category**: A focal-length or shutter-duration interval with explicit boundaries,
  a label, and the number of images assigned to it.
- **Chart selection**: The currently emphasized category within a chart; it affects display
  only and is cleared when the collection changes.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In a personal-use walkthrough, the user can identify the largest category and
  its count and percentage for each of the eight charts within two minutes after results
  appear, using a pointer or keyboard.
- **SC-002**: For a small known collection containing boundary values, every inspected image
  is assigned exactly once in both range charts, and all displayed counts and percentages
  match the expected values, allowing only displayed percentage rounding.
- **SC-003**: In focused checks of zero, partial, and all-unknown metadata, Unknown appears
  in 100% of legends where its count is positive and in 0% of legends where its count is zero.
- **SC-004**: In a personal-use walkthrough, the user can select and clear a chart category
  without changing any chart count or photo contents.
- **SC-005**: In a local run covering startup, analysis, chart interaction, and shutdown,
  photo-file hashes and paths remain unchanged, and monitoring shows no application-initiated
  writes to photos or other user data. WebView2 profile files and operating-system
  access-time updates are permitted.
- **SC-006**: In monitored runs with and without network connectivity, startup, analysis of
  a local collection, chart interaction, and shutdown complete with zero attempts by the
  application or its components to communicate with external hosts or upload or download
  files or other data.

## Assumptions

- This feature changes existing charts, not image discovery, supported formats, exports,
  editing, or the single-user offline workflow.
- The listed focal-length and shutter-speed boundaries are initial defaults; the user-provided
  examples describe whole-millimeter ranges, while the specification also assigns fractional
  values without gaps.
- Pie interaction means inspecting and emphasizing categories, not filtering photos.
- Existing text breakdowns remain available. A zero Unknown count may remain in the separate
  breakdown, but not in the pie legend.
- Photo content protection covers all application-initiated runtime activity, including
  components the application uses. WebView2 profile files and operating-system-maintained
  access timestamps are not photo-content changes.
- Offline operation covers application-initiated runtime activity, including its components;
  unrelated network activity by the operating system or other applications is outside the
  application's control.
- Validation uses a small known collection and focused checks suitable for personal use.
