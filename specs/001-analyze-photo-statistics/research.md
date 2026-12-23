# Research: Analyze Photo Statistics

## Desktop framework

**Decision**: Use Wails v2.15.0 and its React starter on Windows, with Go 1.25 or newer and
Node 22.14.0. Dependency resolution established that Wails v2.15.0 requires Go 1.25; the
originally installed Go 1.24.2 uses Go's automatic toolchain selection.

**Rationale**: The requested framework is already installed locally, as is its React starter.
The [Wails v2 installation guide](https://v2.wails.io/docs/gettingstarted/installation/)
documents Windows, Go, Node, and WebView2 prerequisites. Go methods exposed through Wails
provide a local desktop boundary without a separate network service.

**Alternatives considered**: Wails v3 is newer but requires a different CLI and a newer Go
toolchain; adopting the installed v2 avoids unrelated migration and setup work. A standalone
web server would add a service without meeting a need.

## Fujifilm metadata

**Decision**: Use the official local ExifTool 13.70 Windows distribution from a Go adapter
using `os/exec` and `encoding/json`. Invoke only its read operations, with `-config` and an
empty argument first to disable automatic configuration loading. Bundle its executable and
required `exiftool_files` directory for a Windows release; development can use a locally
installed copy on PATH. Fail visibly when it is missing or cannot run.

**Rationale**: Go's standard image packages do not provide the needed EXIF/RAF metadata
extraction. [ExifTool](https://exiftool.org/) documents support for Fujifilm maker notes and
provides a Windows executable; its [application documentation](https://exiftool.org/exiftool_pod.html)
lists RAF and JPEG reading and distinguishes read arguments from write operations. Its
[Fujifilm tag reference](https://exiftool.org/TagNames/FujiFilm.html) documents
manufacturer-specific metadata. Go handles selection, traversal, parsing, and aggregation
using standard packages; no Go wrapper library is necessary.

**Alternatives considered**: A custom RAF header reader plus
[`go-exif`](https://pkg.go.dev/github.com/dsoprea/go-exif/v3) would require separately parsing
RAF and JPEG containers. The [RAF layout](https://libopenraw.freedesktop.org/formats/raf/)
documents an embedded JPEG, but extraction from its preview alone does not establish that all
available RAF metadata is covered. This makes the custom approach less reliable for the
required fields. An external metadata service is incompatible with offline privacy.

**Validation and limitations**: ExifTool is not currently on PATH. Installation or bundling
is an implementation prerequisite, not a runtime download. Test actual RAF and JPEG samples,
missing tags, Unicode paths, and executable failures. Map missing or invalid values to unknown;
never infer them. Review the distribution license and ship its required companion files.

## Charts and interface

**Decision**: Use Recharts 3.11.3 with a compatible React version, simple chart layouts, and
textual count/percentage equivalents.

**Rationale**: [Recharts package metadata](https://registry.npmjs.org/recharts/3.11.3)
documents React 16.8 through 19 peer compatibility and Node 18 or later. It provides
established React chart components without building charts from scratch.

**Alternatives considered**: Custom SVG charts increase implementation work. Larger dashboard
frameworks add complexity the single-user application does not need.

## Validation scope

**Decision**: Use Go's standard `testing` package for a few focused cases and one manual
desktop walkthrough with a small known Fujifilm collection.

**Rationale**: This covers metadata mapping, aggregation, errors, and read-only behavior in
line with the constitution without a large test suite or user study.

**Alternatives considered**: Full browser automation, extensive format matrices, and
large-scale performance testing are unnecessary for this personal-use release.
