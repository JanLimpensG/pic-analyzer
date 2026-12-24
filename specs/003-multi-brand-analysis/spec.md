# Feature Specification: Multi-Brand Photo Analysis

**Feature Branch**: `003-multi-system-update` (existing branch; no branch hook configured)

**Created**: 2026-12-24

**Status**: Draft

**Input**: Add Sony, Nikon, and Panasonic/Lumix RAW and JPEG support alongside Fujifilm;
show manufacturers with camera and lens names; add a camera-brand proportion chart; and
make chart tables sortable, initially by descending percentage. Add Olympus RAW and JPEG analysis
and use the local sample collection for testing.

## Clarifications

### Session 2026-12-24

- Lens labels use the lens manufacturer's brand, not the camera manufacturer's brand,
  when the two differ and lens manufacturer information is available.
- Q: Which additional RAW files should be supported? → A: Olympus RAW files.
- Q: Which local images should be used for testing? → A: The Fujifilm, Olympus, and Lumix
  samples in `G:\test-pics`.
- Q: Should Olympus JPEG photos be included alongside Olympus RAW files? → A: Yes, include
  Olympus RAW and JPEG.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Analyze a mixed-brand collection (Priority: P1)

A photographer selects a folder containing images from any of the supported camera brands
and sees their combined shooting statistics without losing existing Fujifilm support.

**Why this priority**: Combining the new camera files with existing photos is the core value
of the feature.

**Independent Test**: Analyze the available Fujifilm, Olympus, and Lumix samples in
`G:\test-pics` and use suitable local test data for the remaining supported formats; compare
inspected counts, existing charts, and skipped-file reporting with the known files.

**Acceptance Scenarios**:

1. **Given** a local collection of readable Fujifilm RAF, Sony ARW, Nikon NEF/NRW,
   Panasonic/Lumix RW2, and Olympus ORF images and JPEGs from all five brands, **When**
   the user analyzes the folder, **Then** eligible images from all five brands contribute
   to the same results.
2. **Given** a RAW image and JPEG counterpart, **When** both are inspectable, **Then** each
   file is counted once, as in the existing application.
3. **Given** a JPEG with missing camera manufacturer metadata or a camera manufacturer
   outside the supported brands, **When** the folder is analyzed, **Then** the file is
   excluded and the reason is reported; unreadable and unsupported images remain reported.
4. **Given** an eligible image with missing shooting metadata, **When** analysis completes,
   **Then** it contributes its known values and is counted as Unknown for missing values.
5. **Given** an existing Fujifilm-only collection, **When** it is analyzed, **Then** its
   eligible images and existing statistics remain available.
6. **Given** a supported RAW type whose recorded camera manufacturer conflicts with the
   brand associated with that type, **When** the folder is analyzed, **Then** the file is
   excluded and the conflicting identification is reported.

---

### User Story 2 - Compare camera and lens brands (Priority: P2)

A photographer sees which camera brands are represented and can distinguish similarly named
cameras and lenses from different manufacturers.

**Why this priority**: Clear manufacturer information makes mixed-brand statistics useful
and avoids misleading equipment groupings.

**Independent Test**: Analyze known images from multiple camera brands, including a lens made
by a different manufacturer than its camera; compare brand shares and equipment labels with
the recorded information.

**Acceptance Scenarios**:

1. **Given** inspectable images from supported brands, **When** results are displayed,
   **Then** an interactive camera-brand pie chart shows each represented brand's count and
   percentage of all inspected images, alongside the existing charts.
2. **Given** a camera model and its recorded manufacturer, **When** the camera chart is
   displayed, **Then** the label identifies both without redundantly repeating the brand.
3. **Given** a Sony camera and a Sigma lens with both manufacturers recorded, **When** the
   equipment charts are displayed, **Then** the camera is identified as Sony and the lens as
   Sigma, not as a Sony-manufactured lens.
4. **Given** a known lens model without usable lens manufacturer information, **When** the
   lens chart is displayed, **Then** its recorded model remains available without inventing
   a manufacturer or substituting the camera brand.
5. **Given** a chart with unknown values, **When** its Unknown count is positive, **Then**
   it is included with its correct share; when zero, it is omitted.

---

### User Story 3 - Sort chart tables (Priority: P3)

A photographer can order the table below each pie chart to find the largest, smallest, or
alphabetically named category quickly.

**Why this priority**: Sorting improves the readability of both new and existing statistics.

**Independent Test**: Use a table with known labels and different counts, including a positive
Unknown row; sort each column in both directions and compare the rows and chart.

**Acceptance Scenarios**:

1. **Given** fresh results, **When** any chart table is shown, **Then** its rows are ordered
   by actual percentage descending, with ties ordered by label alphabetically.
2. **Given** a chart table, **When** the user activates the Value, Images, or Share column
   heading, **Then** its rows sort by that column; activating the same heading again reverses
   the order. The selected sort and direction are visible and available to keyboard users.
3. **Given** a positive Unknown row, **When** the table is sorted, **Then** Unknown participates
   in the same ordering as other rows; zero-count Unknown is not displayed.
4. **Given** a chart selection, **When** the user sorts its table, **Then** the pie, its
   selection, category counts, and other tables' sort orders remain unchanged.

### Edge Cases

- Manufacturer spelling and capitalization can vary; recognized equivalents for the same
  camera brand, including Panasonic and Lumix, are combined without inventing a brand.
- RAW files with a supported file type but no usable camera manufacturer remain eligible;
  their brand is Unknown. A JPEG with no usable camera manufacturer remains skipped and
  reported, consistent with the existing eligibility rule.
- Missing model information is Unknown for the corresponding equipment chart; an available
  brand alone does not invent a model. Missing lens manufacturer does not discard a known lens.
- A recorded model name may already contain the manufacturer's name; the displayed label
  must not duplicate it. Different manufacturers with the same model name remain distinguishable.
- Distinct rows whose displayed percentages round to the same value still sort by their
  underlying values, with alphabetical label order for exact ties.
- An empty or all-unknown distribution retains the existing no-data/Unknown behavior.
  Unsupported formats and inaccessible or unreadable files are reported without contributing
  to the inspected total.
- Cancelling selection or encountering an analysis failure preserves previously displayed
  results and table sort states; successful analysis resets tables to the default order.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The application MUST analyze Fujifilm RAF, Sony ARW, Nikon NEF/NRW,
  Panasonic/Lumix RW2, and Olympus ORF RAW files, and JPEG files whose recorded camera
  manufacturer is Fujifilm, Sony, Nikon, Panasonic/Lumix, or Olympus, in the selected folder
  and its accessible descendants.
- **FR-002**: The application MUST combine eligible files from all supported brands into
  one collection, count each inspected file once, retain existing statistics and range
  boundaries, and continue to treat RAW and JPEG counterparts as separate files.
- **FR-003**: The application MUST identify equivalent manufacturer names case-insensitively
  and ignoring surrounding whitespace, combine Panasonic/Lumix variants as Panasonic, and
  preserve other recorded metadata without guessing missing values.
- **FR-004**: The application MUST exclude and report JPEGs with missing or unsupported
  camera manufacturers, and RAW files whose recorded manufacturer conflicts with their
  supported type. It MUST continue to report unsupported, unreadable, and inaccessible items
  separately from inspected images.
- **FR-005**: The application MUST add a camera-brand pie chart and accompanying table,
  applying the existing chart interaction, accessibility, count, percentage, selection,
  empty-state, and Unknown-display rules. Its denominator MUST be all inspected images.
- **FR-006**: Each inspected image MUST contribute exactly once to the camera-brand
  distribution, either to its recognized recorded brand or to Unknown when no usable camera
  manufacturer is recorded. Images with no usable brand MUST NOT be assigned one by guessing.
- **FR-007**: Camera labels MUST show recorded camera manufacturer and model when both are
  usable. Lens labels MUST show recorded lens manufacturer and model when both are usable,
  independently of camera manufacturer. A brand already present in the model label MUST NOT
  be redundantly repeated.
- **FR-008**: Equipment with a missing model MUST be counted as Unknown in its equipment
  chart. When a model is present but its corresponding manufacturer is unavailable, the
  model MUST remain visible without a fabricated manufacturer.
- **FR-009**: All chart tables, including the brand table, MUST default to percentage
  descending using unrounded values, with alphabetical label order for exact ties. A positive
  Unknown row participates in sorting; a zero-count Unknown row is not shown.
- **FR-010**: Users MUST be able to sort each table independently by Value, Images, and
  Share, in ascending or descending order, using a pointer or keyboard. Activating a different
  column initially sorts Value ascending and Images or Share descending; activating the
  selected column reverses its direction. Exact ties use alphabetical label order.
- **FR-011**: The active sort column and direction MUST be visible and conveyed to assistive
  technology. Sorting MUST NOT change chart counts, pie or legend order, chart selection,
  other tables, or the underlying collection.
- **FR-012**: Successful analysis MUST reset table ordering to the default. Cancelled or
  failed analysis MUST retain existing results, chart selections, and table sort states.
- **FR-013**: Analysis MUST NOT modify photo contents or embedded metadata, move, rename,
  create, or delete photo files, or upload photos or their metadata. The existing single-user
  local workflow and permitted local runtime profile remain unchanged.
- **FR-014**: The application MUST remain usable with locally available files without an
  internet connection. This feature MUST NOT introduce online services, uploads, downloads,
  or network dependencies; existing runtime-wide offline compliance remains unverified.
- **FR-015**: Validation MUST use the available Fujifilm RAW/JPEG, Olympus RAW, and Lumix
  RAW samples in `G:\test-pics` locally, without modifying, moving, deleting, or uploading
  them. Missing Sony, Nikon, and other JPEG samples MUST NOT be claimed as real-file checks.

### Key Entities *(include if feature involves data)*

- **Inspected image**: A readable eligible image file with a file type and recorded metadata,
  including camera manufacturer and, when available, camera and lens models and lens maker.
- **Equipment category**: A camera or lens model associated with its own known manufacturer,
  or a model without a known manufacturer; missing models belong to Unknown.
- **Brand distribution**: Image counts and percentages by normalized camera brand, including
  Unknown when applicable, calculated over the inspected collection.
- **Table ordering**: A chart table's selected column and direction; it affects presentation
  only and resets to the default when a new analysis succeeds.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In focused checks covering the five supported RAW brands and supported JPEG
  types, 100% of readable eligible files are counted once and every unsupported or unreadable
  test image is excluded and reported. The available local samples are used for their
  actual formats; coverage without real samples is clearly distinguished.
- **SC-002**: For a known mixed-brand collection, every brand chart count and percentage
  matches the inspected files, including Unknown where applicable, allowing display rounding.
- **SC-003**: In a collection including same-named models and a third-party lens, all known
  camera and lens manufacturers are correctly distinguished without duplication or invention.
- **SC-004**: For every chart table in a focused walkthrough, default percentage order and
  both directions of all three sort columns match the known underlying data, including
  positive Unknown rows and ties, without changing chart counts or selections.
- **SC-005**: In a personal-use walkthrough, the user can identify the largest camera brand
  and its count and percentage within 30 seconds after results appear.
- **SC-006**: In a focused local run, test-photo paths and content hashes remain unchanged
  after analysis, and no photos or photo metadata are uploaded.

## Assumptions

- Scope is the specified common camera RAW types and JPEGs; other RAW extensions, conversions,
  additional brands, video, and new vendor-specific statistics are outside this feature.
- Existing pie interactions, accessible legend, ranges, and lightweight personal-use validation
  remain in place. The visible range labels remain simplified as currently implemented.
- Supported RAW files are accepted by their recognized type if manufacturer metadata is
  missing; such images are Unknown in the camera-brand chart. A recorded conflicting brand
  is reported instead of being assigned to either brand. Brand-identifying JPEG metadata is
  required because JPEG is shared by many camera and non-camera sources.
- Manufacturer data can be absent or inconsistent, especially for third-party or adapted
  lenses. Only recorded usable information is presented; exact brand coverage depends on the
  metadata present in sample files.
- Percentages use the complete inspected-image total, including unknown values. Existing
  skipped-file reporting and non-photo runtime profile behavior remain unchanged.
- `G:\test-pics` currently contains Fujifilm RAF/JPEG, Olympus ORF, and Lumix RW2 samples,
  but no Sony or Nikon images. Use those local originals read-only and use suitable local test
  data for unrepresented formats; do not claim real-photo coverage where it is unavailable.
  No external service or upload is needed; complete runtime network behavior is unverified.
