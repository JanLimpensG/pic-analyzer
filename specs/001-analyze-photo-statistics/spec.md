# Feature Specification: Analyze Photo Statistics

**Feature Branch**: Not applicable; no branch hook is configured

**Created**: 2026-12-23

**Status**: Draft

**Input**: A single-user desktop application that analyzes Fujifilm RAW and JPEG image
metadata in a selected folder and presents charts showing photographic habits, including
aperture, focal length, lens, camera, and other useful statistics. Validation should be
proportionate to personal use.

## Clarifications

### Session 2026-12-23

- Scope: Support Fujifilm RAW and Fujifilm-camera JPEG files for now; other cameras and RAW
  formats are deferred.
- Validation: Use focused, lightweight checks appropriate for personal use.
- Q: How should the app handle JPEG files that do not identify their camera manufacturer?
  → A: Skip and report them.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Explore a photo collection (Priority: P1)

A photographer selects a folder and sees charts showing the apertures, focal lengths, lenses,
and cameras represented in their images.

**Why this priority**: This is the core value of the application: understanding how a
collection was photographed.

**Independent Test**: Select a small folder containing Fujifilm RAF and JPEG files with known
metadata and compare each displayed distribution and total with the known file values.

**Acceptance Scenarios**:

1. **Given** a folder with readable Fujifilm RAF and Fujifilm-camera JPEG images, **When** the
   user selects it for analysis, **Then** the application shows the folder name, a count of
   successfully inspected images, and charts for aperture, focal length, lens, and camera.
2. **Given** images with repeated and different values, **When** analysis completes, **Then**
   each chart shows the number and percentage of inspected images for each value and the
   number with an unknown value.
3. **Given** a collection containing nested folders, **When** the user selects its parent
   folder, **Then** eligible images in the parent and accessible descendant folders are
   included.
4. **Given** existing results, **When** the user selects another folder and its analysis
   completes, **Then** the displayed results describe the new folder rather than combining
   both collections.

---

### User Story 2 - Discover further shooting patterns (Priority: P2)

A photographer explores additional charts to understand exposure choices, shooting dates,
and the balance of file formats in the collection.

**Why this priority**: These views add useful context beyond equipment and focal settings.

**Independent Test**: Analyze a collection with known ISO, shutter speed, capture dates, and
file formats, and verify each chart against those values.

**Acceptance Scenarios**:

1. **Given** available ISO and shutter-speed metadata, **When** results are shown, **Then**
   separate charts show the distribution of each setting.
2. **Given** available capture dates, **When** results are shown, **Then** a chart groups
   images by capture month and year.
3. **Given** both Fujifilm RAF and Fujifilm-camera JPEG images, **When** results are shown,
   **Then** a chart shows the number and percentage of each format in the inspected collection.

---

### User Story 3 - Understand incomplete results (Priority: P3)

A photographer can tell when some files or metadata could not be analyzed, without mistaking
partial results for a complete view.

**Why this priority**: Clear limitations make the statistics trustworthy and actionable.

**Independent Test**: Analyze a folder containing a readable image with missing metadata, an
unreadable image, and an inaccessible subfolder; verify that results and limitations are clear.

**Acceptance Scenarios**:

1. **Given** an image missing a chart's metadata, **When** results are shown, **Then** that
   image is counted as unknown for that chart and its other available values are still used.
2. **Given** an unreadable or unsupported image or inaccessible subfolder, **When** analysis
   finishes, **Then** the application identifies the affected items and explains that results
   may be incomplete while displaying any available results.
3. **Given** an empty folder or a folder with no inspectable images, **When** analysis
   finishes, **Then** the user sees an explanation instead of misleading charts.
4. **Given** a folder selection dialog, **When** the user cancels the selection, **Then**
   any previously displayed results remain unchanged.
5. **Given** a JPEG with no usable camera manufacturer, **When** its folder is analyzed,
   **Then** the JPEG is excluded from statistics and reported as having an unverified origin.
6. **Given** a JPEG identifying a non-Fujifilm manufacturer, **When** its folder is analyzed,
   **Then** the JPEG is excluded from statistics and reported as outside the supported scope.

### Edge Cases

- An eligible image with no usable chart metadata remains in the inspected total and is
  unknown in each metadata-based chart.
- A chart with no known values shows an explicit no-data message and its unknown count.
- A malformed or unreadable image is excluded from the inspected total and reported separately.
- An inaccessible selected folder produces an error; an inaccessible descendant folder is
  reported and other accessible folders are still analyzed.
- Recognized but unsupported image formats, including unsupported RAW variants, are identified
  as skipped rather than silently treated as successfully inspected. Non-image files are ignored.
- JPEG files whose manufacturer is missing or unusable are skipped and reported as unverified;
  JPEG files identifying a non-Fujifilm manufacturer are skipped and reported as outside scope.
- Folder links are not followed, avoiding duplicate traversal and cycles.
- A RAW file and its JPEG counterpart are counted as two image files, not deduplicated.
- Cancelling folder selection does not start analysis or discard current results.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The application MUST let one user select a local folder from a desktop interface
  and analyze eligible files in that folder and its accessible descendant folders.
- **FR-002**: The application MUST inspect Fujifilm RAF RAW files and JPEG files whose camera
  manufacturer metadata identifies Fujifilm. Manufacturer matching MUST ignore letter case
  and surrounding whitespace. It MUST identify recognized but unsupported image formats and
  RAW variants as skipped, ignore non-image files, and present the supported formats to the
  user. Other cameras and RAW formats are outside the current scope.
- **FR-002a**: The application MUST skip JPEG files without a usable manufacturer and report
  them as unverified. It MUST skip JPEG files identifying a non-Fujifilm manufacturer and
  report them as outside scope. Neither group contributes to statistics.
- **FR-003**: The application MUST extract available aperture, focal length, lens, camera,
  ISO, shutter speed, and capture date metadata from each inspectable image.
- **FR-004**: The application MUST show separate charts for aperture, focal length, lens,
  camera, ISO, shutter speed, capture month and year, and RAW versus JPEG format.
- **FR-005**: Each chart MUST display readable category labels, image counts, and percentages
  of the inspected-image total. Each metadata chart MUST also show an unknown category and
  count, including zero, for inspected images without a usable value for that field.
- **FR-006**: Each inspected file MUST contribute exactly once to each chart: to its
  corresponding value or, for a missing or unusable metadata field, to unknown. A RAW and
  JPEG pair MUST be counted as separate files. Percentages MUST use the inspected-image total
  as their denominator.
- **FR-007**: The application MUST show the selected folder, inspected-image total, and
  separate counts of skipped recognized unsupported images, JPEGs with unverified origin,
  out-of-scope JPEGs, and unreadable images. It MUST identify affected files and inaccessible
  folders so the user can locate them.
- **FR-008**: The application MUST show an explicit no-data state when no image is inspectable
  or a metadata chart has no known values, and MUST distinguish an inaccessible selected
  folder from an empty folder.
- **FR-009**: The application MUST report incomplete analysis when images or folders cannot
  be inspected and MUST still show results from inspectable images.
- **FR-010**: Selecting a new folder MUST replace the previous collection's results upon
  completion; cancelling folder selection MUST leave current results unchanged.
- **FR-011**: Analysis MUST NOT create, modify, move, or delete user image files, alter their
  metadata, or modify other user data.
- **FR-012**: The application MUST operate locally for one user without requiring an account
  or uploading images or their metadata.
- **FR-013**: Chart values MUST represent recorded metadata; missing or invalid values MUST
  NOT be invented or inferred. Equivalent representations of the same setting MUST be
  combined into one category.
- **FR-014**: The application MUST ignore folder links rather than follow them, and MUST make
  this scope visible to the user.
- **FR-015**: During analysis, the application MUST indicate that work is in progress and
  identify the selected folder.

### Key Entities *(include if feature involves data)*

- **Selected collection**: A chosen folder and its accessible descendant folders, together
  with inspection status and totals.
- **Image file**: An individual Fujifilm RAF or Fujifilm-camera JPEG file, its inspection
  status, format, and any available photographic metadata.
- **Statistic**: A distribution for one metadata field or format, including categories,
  counts, percentages, and unknown values where applicable.
- **Analysis issue**: A skipped or unreadable image or inaccessible folder that limits the
  completeness of results, including JPEGs with unverified origin or a non-Fujifilm maker.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In a single personal-use walkthrough, the user selects a folder and identifies
  the most common aperture, focal length, lens, and camera within two minutes after results appear.
- **SC-002**: For a small reference collection of at least two Fujifilm RAF and two
  Fujifilm-camera JPEG files with known metadata, all displayed counts and percentages match
  the expected distributions, allowing only displayed percentage rounding.
- **SC-003**: Focused checks using examples of missing chart metadata, an unreadable image,
  an unsupported format, and an unverified JPEG show the appropriate unknown or skipped
  status without inventing metadata.
- **SC-004**: In the reference collection, image contents and metadata remain unchanged after
  analysis. The check also confirms that no other user data is created, modified, moved, or
  deleted by the application.
- **SC-005**: In the personal-use walkthrough, the user can identify that a collection with
  a skipped or unreadable image is incomplete and see why.

## Assumptions

- The first release is a local desktop experience for one user; accounts, collaboration,
  image editing, exporting results, and cloud synchronization are outside this feature.
- Users choose one folder at a time; analysis includes accessible descendants but does not
  follow folder links.
- Counts describe image files, not unique photographic captures. A RAW/JPEG pair is not
  deduplicated.
- Initial format support is Fujifilm RAF and JPEGs whose camera manufacturer identifies
  Fujifilm. Support for other cameras and RAW formats is deferred.
- An RAF file is treated as Fujifilm RAW; an otherwise readable JPEG with missing or unusable
  manufacturer metadata is skipped and reported rather than assumed to be Fujifilm.
- Validation uses a small known collection and focused checks rather than large test datasets
  or a multi-participant usability study.
- Capture-date charts use the recorded calendar month and year without inferring a time zone.
- Category labels present aperture as f-number, focal length in millimeters, and shutter speed
  in seconds; equivalent recorded values are grouped together.
- The application has permission to read the selected files; lack of permission is reported
  when it prevents inspection.
