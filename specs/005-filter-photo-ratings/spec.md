# Feature Specification: Filter Photo Ratings

**Feature Branch**: `005-ratings` (existing branch; no branch hook configured)

**Created**: 2026-12-25

**Status**: Draft

**Input**: Filter photo statistics by a recorded one-to-five-star rating, any rating, or
no rating using a five-star control at the top of the application. Clicking a star fills
it and preceding stars; clicking a lower star reduces the selection; clicking the selected
star again returns the control to zero filled stars.

## Clarifications

### Session 2026-12-25

- Selecting a star matches photos with exactly that rating, not that rating and above.
- Zero filled stars selects unrated photos. Any shows the full collection, including rated
  and unrated photos.
- Rating and pie-chart filters combine: a photo must match both active criteria.
- Fujifilm camera-specific ratings use 0 for unrated and 1-5 for stars in the user's files.
- For now, ignore Nikon camera-specific and Windows/EXIF rating tags and treat photos
  with only those rating sources as unrated, including nonzero values. Embedded XMP
  ratings remain authoritative when present.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Filter by a star rating (Priority: P1)

A photographer uses the star control to view statistics for photos matching a selected
rating, making it easier to understand how highly rated or less highly rated photos were
taken.

**Why this priority**: Filtering by recorded ratings is the feature's primary value.

**Independent Test**: Analyze a collection with known one-through-five-star ratings and
unrated photos. Select each star and compare the selected state, photo count, and charts
with the intended matching photos.

**Acceptance Scenarios**:

1. **Given** a collection is shown with the default No rating mode and no stars filled,
   **When** the user selects the
   fourth star, **Then** the first four stars are filled, the fifth is empty, and the
   displayed statistics use photos rated exactly four stars.
2. **Given** four stars are filled, **When** the user selects the second star, **Then**
   exactly the first two stars are filled and the statistics use photos rated exactly two stars.
3. **Given** two stars are filled, **When** the user selects the second star again, **Then**
   all five stars are empty and only unrated photos match the rating criterion.
4. **Given** a rating criterion is selected, **When** the user examines the results,
   **Then** the active rating mode and matching image count are visible and each affected
   chart and table uses the appropriate matching image count for its percentages.
5. **Given** a known rating and an available keyboard, **When** the user selects and clears
   it without a pointer, **Then** the same state and results are available and the active
   selection is conveyed to assistive technology.

---

### User Story 2 - Explore any or unrated photos (Priority: P2)

A photographer can view photos regardless of rating and can separately find photos that
have no recorded rating.

**Why this priority**: The collection must remain navigable when ratings are absent, and the
user explicitly requested both any-rating and no-rating choices.

**Independent Test**: Analyze a collection containing rated and unrated photos; switch
between the any and no-rating choices and compare matching files and chart totals.

**Acceptance Scenarios**:

1. **Given** rated and unrated photos, **When** the user selects Any, **Then** all inspected
   photos match the rating criterion, including rated, unrated, and invalid-rating photos.
2. **Given** rated and unrated photos, **When** the user selects No rating, **Then** only
   photos without a rating or with an explicit zero rating match the rating criterion, and
   the active No rating state is distinguishable from Any and a selected star criterion.
3. **Given** a selected rating mode with no matching photos, **When** results are shown,
   **Then** the application reports that no photos match instead of showing misleading
   percentages, and the user can change or clear the criterion.

---

### User Story 3 - Use ratings with chart exploration (Priority: P3)

A photographer can continue to explore photo statistics with the existing chart controls
while using the new rating filter.

**Why this priority**: The new control should fit the existing chart-filtering workflow
without silently producing inconsistent statistics.

**Independent Test**: Select a chart category and a rating criterion in each order; compare
the resulting active controls, matching photos, and chart percentages with the clarified
interaction in FR-004.

**Acceptance Scenarios**:

1. **Given** a chart category is selected, **When** the user chooses a rating criterion,
   **Then** both filters remain active and affected charts describe photos matching both.
2. **Given** a rating criterion is selected, **When** the user selects a chart category,
   **Then** both filters remain active and affected charts describe photos matching both.
3. **Given** a rating criterion is active, **When** a new folder is analyzed successfully,
   **Then** the rating control returns to the default No rating state and the chart filter
   clears; cancellation or failed analysis preserves the previous collection and both filter
   states, with errors reported.

### Edge Cases

- Each inspected RAW or JPEG file is counted separately; skipped and unreadable files remain
  excluded and their existing reports remain available.
- A missing rating and an explicitly recorded zero are treated as unrated; invalid or
  unreadable rating values must not be invented as a valid star rating and must be
  distinguishable from known unrated metadata.
- Nikon camera-specific and Windows/EXIF rating tags are deliberately ignored for now;
  without another usable rating source those photos are classified as unrated.
- If all photos are unrated or no photos match the chosen mode, the application provides
  an informative state without dividing by zero, and rating controls remain usable.
- Both Any and No rating show zero filled stars, but their active modes must be visibly and
  accessibly distinguishable. The default zero-filled state is No rating, not Any.
- If changing a rating makes the active chart category unavailable or produces no
  intersection, the chart filter remains visible and independently clearable, and the
  combined result shows an explicit no-match state.
- When a requested update fails, the application reports the error and retains the last
  consistent results and controls.
- The user has not requested changing photo ratings, editing image metadata, or adding a
  rating chart.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The application MUST read available photo rating metadata for each eligible
  inspected image and make one-through-five-star ratings and unrated images available for
  filtering without modifying any photo or its metadata.
- **FR-002**: The top of the results interface MUST provide five individually selectable
  stars. Selecting star N fills stars 1 through N; selecting a different star sets N to
  that star; selecting the already active star clears all five stars.
- **FR-003**: The rating control MUST provide distinct Any and No rating choices. Any
  matches every inspected image, including images with invalid or unreadable rating metadata.
  No rating matches images with missing or zero rating metadata, as well as images whose
  only rating tags are deliberately ignored Nikon camera-specific or Windows/EXIF tags.
  The initial default and
  clicking the already selected star MUST select No rating. Both choices show zero filled
  stars but MUST remain visibly and accessibly distinguishable.
- **FR-004**: A rating criterion and at most one chart category MUST combine by intersection.
  Selecting, changing, or clearing either criterion MUST NOT silently clear the other. When
  a chart filter is active, its source chart MUST describe all images matching the rating
  criterion before applying that chart filter; other charts MUST describe the intersection.
  The active chart category MUST remain independently clearable even when its intersection
  with the rating criterion is empty.
- **FR-005**: Selecting star N MUST match only photos rated exactly N stars.
- **FR-006**: The application MUST show the active rating mode, any active chart criterion,
  and the combined matching count alongside the total inspected count. Affected charts and
  tables MUST use their applicable rating-only or combined subset as their percentage
  denominator and retain Unknown counts for missing chart metadata.
- **FR-007**: Users MUST be able to select, change, and clear the rating modes with pointer
  and keyboard; the selected state and accessible control names MUST be conveyed to
  assistive technology and not rely on color alone.
- **FR-008**: Rating changes and clearing MUST use already analyzed metadata without
  rereading photo files. Successful new analysis resets the rating to No rating and clears
  the chart filter; cancellation or failure preserves the previous collection and both
  filter states.
- **FR-009**: An empty combined subset MUST show an explicit no-matching-photos message
  with usable controls, not misleading combined-subset pies or percentages. If the
  rating-only subset is nonempty and a chart filter is active, its source chart may remain
  visible with its rating-only distribution and independently clearable chart selection.
- **FR-010**: Missing or explicitly zero rating metadata MUST be represented as unrated;
  malformed or unreadable rating metadata MUST be handled explicitly without inventing a
  star rating or silently presenting an error as a valid unrated value. Such images MUST
  remain included under Any and excluded from No rating and exact-star selections; the
  application MUST report their count or a corresponding issue. As an explicit exception,
  ignored Nikon camera-specific and Windows/EXIF rating tags do not establish a rating;
  in the absence of another source, their images are unrated.
- **FR-011**: The feature MUST preserve supported image formats, accessible chart
  interactions, existing skipped-file reports, and per-chart table sorting except where
  the clarified filter interaction requires a change.
- **FR-012**: Rating analysis and filtering MUST NOT modify photo contents or embedded
  metadata, create, move, rename, or delete photo files, or upload photos or metadata. The
  feature MUST work with local files offline and introduce no network dependency.

### Key Entities *(include if feature involves data)*

- **Inspected image**: One eligible image file and its recorded metadata, including a usable
  star rating, an unrated state, or an explicitly identified invalid/unreadable rating.
- **Rating selection**: Exactly one of an exact one-to-five-star criterion, Any, or No
  rating; No rating is the default and both Any and No rating have zero filled stars.
- **Matching subset**: Inspected images satisfying the active rating and any applicable
  chart criteria.
- **Chart distribution**: Image counts and percentages calculated over the applicable
  collection or matching subset.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In a known collection containing ratings 1 through 5, unrated photos, and
  invalid rating metadata, 100% of checked selections match the exact, Any, or No rating
  rules and no invalid value is presented as a fabricated valid rating.
- **SC-002**: In a focused walkthrough, selecting stars 4, then 2, then 2 again produces
  four, two, then zero filled stars, with matching chart results at every step.
- **SC-003**: For every checked filter mode, affected chart counts and percentages match
  the known applicable subset, including Unknown values and empty subsets.
- **SC-004**: A user can select a rating, identify the matching count, and return to the
  default rating state within 30 seconds after initial analysis using either pointer or
  keyboard.
- **SC-005**: In a local validation, photo paths, contents, and embedded metadata remain
  unchanged. Offline and network behavior are claimed verified only with appropriate
  runtime evidence.
- **SC-006**: In checks applying rating and chart filters in either order, 100% of checked
  combined counts equal the intersection; clearing either filter preserves the other.

## Assumptions

- This feature reads ratings from metadata in the supported image files; external rating
  catalogs and separate sidecar files are outside the initial scope.
- Ratings are whole numbers from 1 through 5. Missing and zero are unrated; other unusable
  values are explicitly identified rather than silently converted to a valid rating.
- RAW and JPEG counterparts remain separate files, as in the existing application.
- The control filters results only; it does not assign or change ratings, modify photos, or
  add a new rating chart.
- The local single-user workflow remains unchanged. Existing runtime-wide offline compliance
  is unverified; this feature introduces no network interaction.
