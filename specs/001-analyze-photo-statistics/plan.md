# Implementation Plan: Analyze Photo Statistics

**Branch**: `master` | **Feature directory**: `001-analyze-photo-statistics` |
**Date**: 2026-12-23 | **Spec**: [spec.md](./spec.md)

## Summary

Build a simple, offline Wails desktop application with a Go backend and React interface. The
user selects a folder, the backend reads metadata from Fujifilm RAF files and
Fujifilm-camera JPEGs, and the interface presents eight distributions and any analysis
issues. Use Go's standard library for filesystem traversal, process execution, data
processing, and tests. Use ExifTool in read-only mode for metadata, because Go's standard
library has no EXIF/RAF metadata reader; use Recharts for charts.

## Technical Context

**Language/Version**: Go 1.25 or newer (required by Wails v2.15.0); JavaScript/JSX with React;
Node.js 22.14.0.

**Primary Dependencies**: Wails v2.15.0 (installed CLI and matching Go module), React,
Recharts 3.11.3, and ExifTool 13.70 (local executable and its distribution files).
Use compatible frontend dependency versions and commit the npm lockfile during implementation.

**Storage**: Local selected image files are read-only; results and issues exist only in
memory. No database or application-created user data.

**Testing**: Go standard `testing` package and small table-driven checks; frontend production
build and one manual desktop walkthrough. Use a small local Fujifilm fixture set.

**Target Platform**: Windows 10/11 desktop, AMD64 initially. WebView2 runtime is required.

**Project Type**: Single-user desktop application.

**Performance Goals**: Show the selected folder and a working indicator during analysis.
No throughput target is imposed; a user can identify the main distributions within two minutes
after results appear.

**Constraints**: Offline, no accounts or uploads, no image or other user-data writes, no
following folder links, and no invented metadata. Scope is Fujifilm RAF and confirmed
Fujifilm-camera JPEGs. Use standard Go packages when suitable.

**Scale/Scope**: One local folder tree per analysis; one user; small fixture-based validation.
Other camera formats, editing, export, and cloud services are deferred.

## Constitution Check

**Pre-research: PASS.**

- **Single-user simplicity**: One local desktop process and one user; no accounts or services.
- **Read-only operation**: Traverse with read-only operations and invoke ExifTool with
  read-only arguments only; do not write image files, metadata, or other user data.
- **Image metadata statistics**: Support both Fujifilm RAF and JPEG; show explicit unknown,
  skipped, and error states rather than fabricated values.
- **Complete documentation**: Document modules, functions, interfaces, important constraints,
  and failure modes as the code is written.
- **Verifiable correctness**: Use focused standard-library tests and a small manual walkthrough
  for extraction, aggregation, error handling, and read-only operation.

**Post-design: PASS.** The model and desktop contract preserve these gates. ExifTool is a
local, explicit external dependency because the Go standard library does not parse the
required metadata. Its absence or execution failure must be surfaced, not silently treated as
an empty collection.

## Project Structure

### Documentation (this feature)

```text
specs/001-analyze-photo-statistics/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── contracts/
│   └── desktop-interface.md
├── quickstart.md
└── tasks.md             # Later /speckit-tasks output
```

### Source Code (repository root)

```text
app.go                   # Wails-bound folder selection and analysis methods
main.go                  # Wails startup
internal/
├── analysis/            # Traversal, eligibility, distributions, and issues
└── metadata/            # Read-only ExifTool invocation and metadata mapping
frontend/
├── src/                 # React dashboard, charts, states, and styles
└── package.json
```

**Structure Decision**: Use the Wails React starter layout and a small Go `internal` backend;
avoid a server, database, or unnecessary abstraction layers. Exact generated Wails assets and
bindings follow the selected starter. Package the official Windows ExifTool executable and
its required companion directory alongside the application; development may use ExifTool on
PATH. Do not fetch it at runtime. Handle its license and distribution requirements.

## Implementation Approach

1. Initialize the Wails v2 React project without overwriting existing specification files.
   Pin the matching Wails v2 module and compatible React/Recharts versions.
2. Select a directory through Wails; distinguish cancel from failure. Run analysis through
   an asynchronous frontend binding while keeping existing results until success.
3. Walk accessible directories without following folder links. Classify RAF, JPEG, recognized
   unsupported image types, and other files. Reject inaccessible selected roots explicitly;
   preserve per-file and descendant-folder issues.
4. Invoke the local ExifTool through Go `os/exec` without a shell, using bounded batches,
   documented metadata-reading arguments, and structured output. Pass `-config` followed by
   an empty    argument first to disable automatic user configuration. Send absolute filenames over a
   UTF-8 argument stream so Windows Unicode paths work. Never pass write, rename, copy, or
   output-file options. Decode the fields required by the spec and surface process,
   malformed-output, and per-file errors. Check Windows Unicode paths with local fixtures.
5. Normalize recorded values and aggregate each eligible image once per chart; compute
   counts, unknowns, and percentages against the inspected total. Keep issue reasons separate.
6. Render a clean React dashboard using Recharts, visible labels/counts, a list of issues,
   explicit no-data states, and accessible text equivalents for chart values.
7. Verify against the small fixture set in [quickstart.md](./quickstart.md), including hashes
   and modification times, and use focused Go tests rather than broad test infrastructure.

## Complexity Tracking

No constitutional violations require justification. ExifTool adds a packaged local executable,
but avoids implementing a fragile RAF and Fujifilm metadata parser.
