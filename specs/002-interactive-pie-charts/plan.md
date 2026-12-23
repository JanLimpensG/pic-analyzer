# Implementation Plan: Interactive Pie Charts

**Feature**: `002-interactive-pie-charts` | **Date**: 2026-12-23 |
**Spec**: [spec.md](./spec.md)

## Summary

Keep the existing Wails, Go, React, Recharts, and ExifTool stack. Replace eight bar charts
with interactive pie charts and aggregate focal lengths and shutter speeds into the specified
ranges. Keep photo contents and embedded metadata unchanged, preserve issue reporting, and
keep the application offline. The user permits WebView2 profile files and OS-maintained
access-time changes. Offline compliance remains a release gate, not an established fact.

## Technical Context

**Languages**: Go 1.25 or newer; JavaScript/JSX with React.

**Dependencies**: Wails v2.15.0, WebView2, Recharts 3.11.3, and local ExifTool 13.70.
Use Go's standard library where suitable; keep existing dependencies.

**Storage**: Analysis results and selection state are in memory. WebView2 may maintain its
own dedicated local profile. No database or modification of photo contents or other user data.

**Testing**: Focused Go standard-library tests, frontend build, manual chart walkthrough,
photo-content checks, and monitored offline validation. Do not upload local images or data.

**Target**: Windows 10/11 desktop, AMD64 initially.

**Performance**: Maintain responsive status during analysis and meet SC-001's two-minute
post-results walkthrough. No new throughput target.

**Constraints**: Fujifilm RAF and JPEG; local-only operation; no application-initiated
external communication, uploads, downloads, or changes to photo contents and embedded
metadata. Unavailable network-backed inputs must be reported without network retrieval.

**Scope**: One user, eight charts, one selected collection at a time.

## Constitution Check

**Pre-research: PASS with validation gate.**

- **Single-user simplicity**: Keep one local desktop application and no accounts or services.
- **Read-only operation**: Do not create, edit, move, rename, or delete photo files, change
  their embedded metadata, or intentionally modify other user data. The user permits
  WebView2's app-owned profile and OS-maintained access timestamps.
- **Image metadata statistics**: Preserve Fujifilm support and explicit unknown and issue
  reporting; do not infer missing values.
- **Complete documentation**: Document changed modules, functions, interfaces, limitations,
  and failure modes using existing conventions.
- **Verifiable correctness**: Use focused checks for grouping, charts, photo contents, and
  offline behavior. A build or mock alone cannot establish runtime compliance.

**Post-design: CONDITIONAL.** The proposed model and contract preserve these principles,
but the release gate remains open until actual Wails/WebView2, picker, ExifTool, and
network-backed-input behavior meet FR-014, FR-015, SC-005, and SC-006 in monitored runs.
Microsoft documents required WebView2 diagnostic collection and default crash-report
transmission, so a supported way to meet the no-network-attempt requirement is not yet
established. If it cannot be established, do not claim compliance or release the feature.

## Project Structure

```text
app.go                       # Wails-bound folder selection and analysis
main.go                      # Wails and embedded frontend startup
internal/analysis/           # Scanning, aggregation, and Go tests
internal/metadata/           # ExifTool adapter and metadata tests
frontend/src/components/     # Shared distribution and shooting charts
frontend/src/App.jsx         # Collection and selection lifecycle
frontend/src/App.css         # Dashboard styling
specs/002-interactive-pie-charts/
  spec.md
  plan.md
  research.md
  data-model.md
  contracts/desktop-interface.md
  quickstart.md
  tasks.md                   # Later /speckit-tasks output
```

## Implementation Approach

1. Retain the existing response shape. Group finite, positive focal lengths and shutter
   durations in Go before formatting. Assign each observation exactly once, preserve unknowns
   and the inspected-image denominator, and test every boundary and representative fractions.
2. Replace the shared bar component with Recharts pie slices and an accessible interactive
   legend. Show only positive-count slices, including Unknown when present; retain the text
   breakdown and explicit all-unknown and empty states.
3. Keep pinned selection separately per chart; pointer hover and keyboard focus provide
   transient emphasis when nothing is pinned. Clicking or keyboard activation toggles it.
   Clear selections on every successful replacement, including re-analysis of the same
   folder; cancellation or failure retains prior results.
4. Preserve local metadata reads and embedded assets. Restrict photo inputs and executable
   dependencies to locally available files; reject remote or cloud-only inputs visibly
   before any retrieval. Do not silently fall back to external resources or download tools.
5. Use a dedicated local WebView2 profile rather than sharing unrelated user data; report a
   missing runtime or unavailable local profile without initiating a download. Examine
   framework and helper behavior, not just application source, for external requests.
6. Validate [quickstart.md](./quickstart.md), including monitored connected and disconnected
   runs, blocked as well as successful connection attempts, local and network-only inputs,
   hash checks, and a native interaction walkthrough. A firewall alone does not demonstrate
   zero attempted connections. Treat unverified runtime behavior as a failed release gate.

## Complexity Tracking

No constitutional exception is requested. The WebView2 profile is app-owned runtime data
explicitly permitted by the user; photo contents and other user data remain protected.
