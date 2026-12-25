# Implementation Plan: Filter Photo Ratings

**Branch**: `005-ratings` | **Date**: 2026-12-25 | **Spec**: [spec.md](./spec.md)

## Summary

Read embedded star ratings during analysis and retain an explicit rated, unrated, or
invalid state per inspected image. Add an accessible five-star, Any, and No rating
control. Derive a rating-only baseline and its intersection with the optional existing
chart filter from retained observations, keeping full-collection category identities and
publishing each view atomically. No rating is the default after a successful analysis.

## Technical Context

**Language/Version**: Go 1.25; JavaScript and React 19.

**Primary Dependencies**: Wails 2.15, Recharts 3.11, existing local ExifTool, Vite.

**Storage**: Read-only local RAW/JPEG files; per-file metadata and assignments retained
in memory for the current collection. No database or sidecar import.

**Testing**: Focused Go metadata, analysis and binding tests; frontend build and a
small synthetic interaction walkthrough. Optional local real-photo validation.

**Target Platform**: Windows desktop with WebView2.

**Project Type**: Single-user desktop application.

**Performance Goals**: No image rereads for filter changes; usable interactive controls
and the specification's 30-second rating-selection walkthrough. No invented latency or
memory threshold.

**Constraints**: Local embedded metadata only, no photo or metadata writes, uploads, new
network dependencies, or new rating chart. Preserve chart identities, sort state, error
handling and existing supported formats. Runtime-wide offline behavior is not yet verified.

**Scale/Scope**: One in-memory collection and one user; no accounts or shared service.

## Constitution Check

| Principle | Before research | After design |
|-----------|-----------------|--------------|
| Single-user simplicity | Pass: local filtering only. | Pass: extend existing collection and controls. |
| Read-only operation | Pass: metadata extraction only. | Pass: read-only ExifTool calls; no image writes. |
| Image metadata statistics | Pass: rating filters existing RAW/JPEG statistics. | Pass: missing and invalid ratings are distinct. |
| Complete documentation | Pass: document interfaces and constraints. | Pass: update affected code and user documentation during implementation. |
| Verifiable correctness | Pass: focused checks planned. | Pass: test decoding, subset arithmetic, failures and read-only behavior. |

No constitutional exception is proposed. Offline/native runtime claims remain conditional
on appropriate verification; see [quickstart.md](./quickstart.md).

## Project Structure

### Documentation

```text
specs/005-filter-photo-ratings/
  spec.md
  plan.md
  research.md
  data-model.md
  contracts/desktop-interface.md
  quickstart.md
  tasks.md                       # generated later by /speckit-tasks
```

### Source Code

```text
internal/metadata/               # ExifTool extraction and observations
internal/analysis/               # retained collection, category assignments and views
app.go                           # Wails analysis and filtering bindings
frontend/src/App.jsx             # committed selection and asynchronous coordination
frontend/src/components/         # accessible rating and existing chart controls
frontend/src/App.css             # control and empty-state styling
```

**Structure Decision**: Extend existing Go and React components rather than introducing a
new service or persistence layer. Regenerate Wails bindings if the exported contract changes.

## Implementation Sequence

1. Implement and document source-aware extraction and explicit rating states; test numeric
   values, duplicate/conflicting tags, invalid data and read-only arguments.
2. Derive rating-only and combined views over the retained collection; validate stable
   full-collection category identities, zero intersections and denominator arithmetic.
3. Integrate a revision-checked atomic Wails contract and successful-analysis default;
   preserve committed state on cancellation or failure.
4. Add accessible rating controls, independent chart clearing, empty/error states and
   sorting preservation; update user-facing documentation.
5. Run focused offline checks and the documented interaction walkthrough; report unverified
   native, network and real-rating limitations rather than claiming them as tested.

## Complexity Tracking

No constitutional violations or additional infrastructure.
